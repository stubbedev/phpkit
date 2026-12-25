<?php

declare(strict_types=1);

final class ExportedRoutes
{
    public static function export(mixed $value): string
    {
        if (null === $value) {
            return 'null';
        }
        if (is_object($value)) {
            throw new InvalidArgumentException(get_debug_type($value));
        }
        if (!is_array($value)) {
            return str_replace("\n", '\'."\n".\'', var_export($value, true));
        }

        return '['.implode(', ', array_map([__CLASS__, 'export'], $value)).']';
    }

    /** @return array<array-key, mixed> */
    public static function exported(array $route): array
    {
        return array_map([__CLASS__, 'export'], $route);
    }

    public static function line(array $route): string
    {
        return vsprintf("[%s, %s, %s, %s, %s, %s, %s],\n", self::exported($route));
    }
}

$refuses = static function (mixed $value): bool {
    try {
        ExportedRoutes::exported([$value]);
    } catch (InvalidArgumentException) {
        return true;
    }

    return false;
};
$stringable = new class {
    public function __toString(): string
    {
        return 'route';
    }
};
$stream = fopen('php://memory', 'r');
$values = [null, true, 1, 1.5, "a\nb", ['id' => [1, null]], $stream];

return array_filter(ExportedRoutes::exported($values), is_string(...)) === ExportedRoutes::exported($values)
    && ExportedRoutes::line($values) === "[null, true, 1, 1.5, 'a'.\"\\n\".'b', [[1, null]], NULL],\n"
    && $refuses(new stdClass())
    && $refuses($stringable)
    && $refuses(static fn (): int => 1);
