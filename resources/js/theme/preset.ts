import { definePreset } from '@primeuix/themes';
import Aura from '@primeuix/themes/aura';

export default definePreset(Aura, {
    semantic: {
        primary: {
            50: '#f0f7f3',
            100: '#dceee4',
            200: '#badccb',
            300: '#8cc5aa',
            400: '#4fb38a',
            500: '#378b67',
            600: '#267354',
            700: '#1f5c45',
            800: '#1a4a38',
            900: '#153c2e',
            950: '#0b231a',
        },
        colorScheme: {
            light: {
                surface: {
                    0: '#ffffff',
                    50: '#f7f7f5',
                    100: '#f0f1ee',
                    200: '#e4e5e1',
                    300: '#cdd0cb',
                    400: '#a2a7a3',
                    500: '#7a807c',
                    600: '#5f6461',
                    700: '#474c49',
                    800: '#2f3331',
                    900: '#1e2120',
                    950: '#17191a',
                },
                primary: {
                    color: '{primary.700}',
                    contrastColor: '#ffffff',
                    hoverColor: '{primary.800}',
                    activeColor: '{primary.900}',
                },
                highlight: {
                    background: '{primary.50}',
                    focusBackground: '{primary.100}',
                    color: '{primary.800}',
                    focusColor: '{primary.900}',
                },
            },
            dark: {
                surface: {
                    0: '#ffffff',
                    50: '#e7eae8',
                    100: '#c5ccc8',
                    200: '#a6aeaa',
                    300: '#8e9692',
                    400: '#6e7672',
                    500: '#4e5552',
                    600: '#353b38',
                    700: '#272d2a',
                    800: '#1c211f',
                    900: '#161a18',
                    950: '#0f1211',
                },
                primary: {
                    color: '{primary.400}',
                    contrastColor: '#06140e',
                    hoverColor: '{primary.300}',
                    activeColor: '{primary.200}',
                },
                highlight: {
                    background: 'color-mix(in srgb, {primary.400}, transparent 84%)',
                    focusBackground: 'color-mix(in srgb, {primary.400}, transparent 76%)',
                    color: '{primary.200}',
                    focusColor: '{primary.100}',
                },
            },
        },
    },
});
