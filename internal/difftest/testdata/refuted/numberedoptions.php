<?php

declare(strict_types=1);

final class NumberedOptions
{
    private const KNOWN = ['transport_sharing' => true];

    public static function refused(array $options): string
    {
        foreach ($options as $name => $_) {
            if (!isset(self::KNOWN[$name])) {
                return self::escape((string) $name);
            }
        }

        return '';
    }

    public static function refusedUncast(array $options): string
    {
        foreach ($options as $name => $_) {
            if (!isset(self::KNOWN[$name])) {
                return self::escape($name);
            }
        }

        return '';
    }

    private static function escape(string $value): string
    {
        return $value;
    }
}

try {
    NumberedOptions::refusedUncast([5 => 1]);

    return false;
} catch (\TypeError) {
    return NumberedOptions::refused([5 => 1]) === '5';
}
