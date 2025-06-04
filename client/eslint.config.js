// @ts-check
import eslint from "@eslint/js";
import eslintConfigPrettier from "eslint-config-prettier";
import eslintPluginVue from "eslint-plugin-vue";
import globals from "globals";
import tsEslint from "typescript-eslint";

export default tsEslint.config(
  { ignores: ["*.d.ts", "**/coverage", "**/dist"] },
  {
    extends: [
      eslint.configs.recommended,
      ...tsEslint.configs.recommended,
      ...eslintPluginVue.configs["flat/recommended"]
    ],
    files: ["**/*.{ts,vue}"],
    languageOptions: {
      ecmaVersion: "latest",
      sourceType: "module",
      globals: globals.browser,
      parserOptions: {
        parser: tsEslint.parser
      }
    },
    rules: {
      "prefer-const": "warn",
      "no-constant-binary-expression": "error",
      "@typescript-eslint/no-unused-vars": [
        "warn",
        {
          "argsIgnorePattern": "^_$",
          "varsIgnorePattern": "^_$",
          "caughtErrorsIgnorePattern": "^_$"
        }
      ],
      "vue/no-mutating-props": ["error", {
        "shallowOnly": true
      }]
    }
  },
  eslintConfigPrettier
);