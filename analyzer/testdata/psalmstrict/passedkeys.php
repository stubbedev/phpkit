<?php

namespace PassedKeys;

final class Formatter
{
    public static function escape(string $text): string { return trim($text); }

    public static function numbered(int|string $key): string { return (string) $key; }

    /**
     * @param string[] $choices
     *
     * @return string[]
     */
    public function choices(array $choices): array
    {
        $lines = [];
        foreach ($choices as $key => $value) {
            $lines[] = self::escape($key).self::escape($key).self::numbered($key).$value;
        }

        return $lines;
    }

    /** @param string[]|string $path */
    public function localized(array|string $path, string $prefix): void
    {
        $paths = [];
        if (\is_array($path)) {
            foreach ($path as $locale => $localized) {
                $paths[$locale] = $prefix.$localized;
            }
        } else {
            $paths[] = $prefix.$path;
        }
        foreach ($paths as $locale => $localized) {
            if (0 !== $locale) {
                echo preg_quote($locale), $localized;
            }
        }
    }

    /** @param array<string, string> $names */
    public function named(array $names): void
    {
        foreach ($names as $name => $value) {
            echo self::escape($name), self::escape($name), $value;
        }
    }

    public function guessed(mixed $value): void
    {
        echo self::escape($value), self::escape($value);
    }
}
