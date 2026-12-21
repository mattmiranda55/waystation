package actions

import (
	"context"
	"path"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// DefaultBrandColor is Waystation green, which the app and emails use until an admin picks a color.
const DefaultBrandColor = "#267354"

type Brand struct {
	Name        string  `json:"name"`
	Color       *string `json:"color"`
	LogoURL     *string `json:"logo_url"`
	LogoDarkURL *string `json:"logo_dark_url"`
}

// CurrentBrand is the install's brand. It's empty before setup has run.
func CurrentBrand(ctx context.Context) (Brand, error) {
	settings, err := models.CurrentSettings(ctx)
	if err != nil || settings == nil {
		return Brand{}, err
	}

	brand := Brand{Name: settings.OrganizationName, Color: settings.BrandColor}
	if settings.BrandLogo != nil {
		brand.LogoURL = new(logoURL(ctx, "logo", *settings.BrandLogo))
	}
	if settings.BrandLogoDark != nil {
		brand.LogoDarkURL = new(logoURL(ctx, "logo-dark", *settings.BrandLogoDark))
	}

	return brand, nil
}

// logoURL names the stored file in the query so a new logo gets past browser and mail client caches.
func logoURL(ctx context.Context, name, stored string) string {
	return urls.To(ctx, "/brand/"+name+"?v="+strings.TrimSuffix(path.Base(stored), path.Ext(stored)))
}

// BrandValues fills the brand merge fields. Without a logo, brand.logo_url is empty.
func BrandValues(brand Brand) map[string]string {
	values := map[string]string{"brand.color": DefaultBrandColor, "brand.logo_url": ""}
	if brand.Color != nil {
		values["brand.color"] = *brand.Color
	}
	if brand.LogoURL != nil {
		values["brand.logo_url"] = *brand.LogoURL
	}

	return values
}

type BrandForm struct {
	Color          string      `json:"color"`
	Logo           *web.Upload `json:"logo"`
	LogoDark       *web.Upload `json:"logo_dark"`
	RemoveLogo     string      `json:"remove_logo"`
	RemoveLogoDark string      `json:"remove_logo_dark"`
}

func (f *BrandForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Color, rule.Message(rule.Regex(`^#[0-9a-fA-F]{6}$`), "Enter a hex color like #1f5c45.")),
		rule.Field(&f.Logo, rule.Message(rule.Mimes("png"), "Upload a PNG."), rule.Message(rule.Max(1024), "Use a logo under 1 MB.")),
		rule.Field(&f.LogoDark, rule.Message(rule.Mimes("png"), "Upload a PNG."), rule.Message(rule.Max(1024), "Use a logo under 1 MB.")),
		rule.Field(&f.RemoveLogo, rule.In("", "0", "1")),
		rule.Field(&f.RemoveLogoDark, rule.In("", "0", "1")),
	)
}

// SaveBrand stores the brand color and any new or removed logos. Replaced files are deleted once the settings point
// at the new ones.
func SaveBrand(ctx context.Context, settings *models.Settings, form BrandForm) error {
	values := db.Values{"brand_color": nil}
	if form.Color != "" {
		values["brand_color"] = strings.ToLower(form.Color)
	}
	replaced := []string{}
	for _, logo := range []struct {
		column  string
		upload  *web.Upload
		remove  bool
		current *string
	}{
		{"brand_logo", form.Logo, form.RemoveLogo == "1", settings.BrandLogo},
		{"brand_logo_dark", form.LogoDark, form.RemoveLogoDark == "1", settings.BrandLogoDark},
	} {
		switch {
		case logo.upload != nil:
			stored, err := logo.upload.Store(ctx, storage.From(ctx), "brand")
			if err != nil {
				return err
			}
			values[logo.column] = stored
		case logo.remove:
			values[logo.column] = nil
		default:
			continue
		}
		if logo.current != nil {
			replaced = append(replaced, *logo.current)
		}
	}

	if err := model.Update(ctx, settings, values); err != nil {
		return err
	}
	for _, old := range replaced {
		if err := storage.Delete(ctx, old); err != nil {
			return err
		}
	}

	return nil
}
