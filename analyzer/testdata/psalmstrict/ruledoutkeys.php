<?php

namespace PsalmStrict\RuledOutKeys;

/** @param array<string, int> $values */
function chained(string $key, array $values, bool $strict): string
{
    if (array_key_exists($key, $values)) {
        return 'held';
    } elseif ($strict && !array_key_exists($key, $values)) {
        return 'missing';
    }

    return '';
}

/** @param array<string, int> $values */
function named(object $source, array $values): string
{
    if (key_exists($key = $source::class, $values)) {
        return 'held';
    }

    return !key_exists($key, $values) ? 'missing' : '';
}

/** @param array<string, int> $values */
function filled(string $key, string $other, array $values): string
{
    if (array_key_exists($key, $values)) {
        return 'held';
    }
    $values[$other] = 1;

    return !array_key_exists($key, $values) ? 'missing' : '';
}

/** @param array<string, int> $values */
function renamed(string $key, string $other, array $values): string
{
    if (array_key_exists($key, $values)) {
        return 'held';
    }
    $key .= $other;

    return !array_key_exists($key, $values) ? 'missing' : '';
}

/** @param array<string, int> $values */
function sometimes(string $key, array $values, bool $strict): string
{
    if ($strict && array_key_exists($key, $values)) {
        return 'held';
    }

    return !array_key_exists($key, $values) ? 'missing' : '';
}

/** @param array<string, int> $values */
function other(string $key, string $other, array $values): string
{
    if (array_key_exists($key, $values)) {
        return 'held';
    }

    return !array_key_exists($other, $values) ? 'missing' : '';
}
