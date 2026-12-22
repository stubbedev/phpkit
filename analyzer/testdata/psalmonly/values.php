<?php

namespace App\Values;

global $configuration;

function configured(): void
{
    global $configuration;
    echo gettype($configuration);
}

function casts(int $flags): int
{
    $first = (int) ['hello'];
    $second = (int) '5';
    return ($flags | 1.5) + (7 % 2.0) + (5.5 % 2) + $first + $second;
}

function searches(string $text): bool
{
    return strpos('.', $text) !== false
        || strpos($text, '.') !== false
        || str_contains('abcdefghijklmnopqrstuvwxyz', $text);
}

function writes(string $text, mixed $letter, string $known): string
{
    $text[0] = $letter;
    $text[1] = $known;
    return $text;
}

/**
 * @param array<string, int> $byName
 * @param array<int> $any
 * @param array-key $key
 */
function reads(array $byName, array $any, int|string $key, string $name): int
{
    return $byName[$key] + $any[$key] + $byName[$name];
}

function counts(): int
{
    $total = 0;
    foreach ([1, 2, 3] as $number) {
        switch ($number) {
            case 2:
                continue;
            case 3:
                continue 2;
        }
        $total += $number;
    }
    $i = 0;
    for ($i = 10; ; $i -= 3) {
        if ($i < 0) {
            $i = 0;
            break;
        }
        $total++;
    }
    return $total + $i;
}

final class Permission
{
    public const int READ = 1;
    public const int WRITE = 2;
    public const int DELETE = 4;

    /** @param int-mask-of<self::*> $granted */
    public static function describe(int $granted): string
    {
        if ($granted === self::READ || $granted > self::WRITE) {
            return 'some';
        }
        return 'few';
    }

    /** @param int-mask-of<self::*> $granted */
    public static function empties(int $granted): bool
    {
        return $granted === 0 || $granted === 7 || ($granted & self::READ) === self::READ;
    }

    /** @param int-mask-of<self::*> $granted */
    public static function matches(int $granted): string
    {
        return match ($granted) {
            self::READ => 'read',
            0 => 'none',
            default => 'some',
        };
    }
}

function annotated(string $text): string
{
    /** @var string $copy */
    $copy = trim($text);
    /** @var non-empty-string $filled */
    $filled = trim($text);
    return $copy . $filled;
}

function filters(string $input): void
{
    filter_var($input, FILTER_VALIDATE_INT, FILTER_FLAG_IPV4);
    filter_var($input, FILTER_VALIDATE_INT, ['options' => ['regexp' => '/a/']]);
    filter_var($input, FILTER_VALIDATE_INT, ['min_range' => 1]);
    filter_var($input, FILTER_VALIDATE_INT, ['options' => ['default' => 1], 'flags' => FILTER_NULL_ON_FAILURE]);
    filter_var($input, FILTER_UNSAFE_RAW, FILTER_FLAG_STRIP_LOW | FILTER_FLAG_ENCODE_LOW);
    filter_var($input, FILTER_UNSAFE_RAW, FILTER_NULL_ON_FAILURE);
    filter_var($input, FILTER_VALIDATE_INT, ['options' => ['min_range' => 1, 'default' => 1]]);
    filter_var($input, FILTER_VALIDATE_IP, FILTER_FLAG_IPV4 | FILTER_FLAG_NO_PRIV_RANGE | FILTER_NULL_ON_FAILURE);
}

/** @param class-string $safe */
function builds(string $class, string $safe, string $guarded): void
{
    echo $safe::name(), $class::name(), get_class(new $class());
    if (method_exists($guarded, 'name')) {
        echo $guarded::name();
    }
}

function thrown(\Throwable $e): bool
{
    return $e::class === 'RuntimeException' || $e::class === 'the message' || $e::class === \LogicException::class;
}

final class Defaults
{
    /** @var int-mask-of<Permission::*> */
    public static int $granted = 0;

    /** @param int-mask-of<Permission::*>|null $granted */
    public static function reassigned(?int $granted = null): bool
    {
        $granted ??= self::$granted;

        return $granted === Permission::READ;
    }

    /** @param int-mask-of<Permission::*> $granted */
    public static function captured(int $granted): \Closure
    {
        return static function () use ($granted): bool {
            return $granted === Permission::READ;
        };
    }
}
