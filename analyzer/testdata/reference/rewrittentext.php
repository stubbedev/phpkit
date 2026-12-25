<?php

declare(strict_types=1);

namespace RewrittenText;

function unknownKey(string $text, mixed $key): string
{
    $text[$key] = 'x';

    return $text;
}

/** @param non-empty-string $text */
function keepsLength(string $text, mixed $key): string
{
    $text[$key] = 'x';
    if ($text === '') {
        return 'never';
    }

    return $text;
}

function mayStayEmpty(string $text, mixed $key): string
{
    $text[$key] = 'x';
    if ($text === '') {
        return 'empty';
    }

    return $text;
}

/**
 * @param array<int, string>|string $either
 * @return array<string>
 */
function textOrItems(array|string $either, mixed $key): array
{
    $either[$key] = 'x';
    if (is_string($either)) {
        return [$either];
    }

    return $either;
}

/**
 * @param array<string, string>|string $either
 * @return array<string>
 */
function refusedByText(array|string $either): array
{
    $either['key'] = 'x';

    return $either;
}

function numericText(string $text, string $key): string
{
    $text[$key] = 'x';

    return $text;
}

function returnsArray(string $text, mixed $key): array
{
    $text[$key] = 'x';

    return $text;
}
