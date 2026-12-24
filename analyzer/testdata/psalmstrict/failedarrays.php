<?php

namespace App\FailedArrays;

function scheme(string $url): string
{
    return parse_url($url)['scheme'];
}

function guarded(string $url): string
{
    $parts = parse_url($url);
    if ($parts === false || !isset($parts['scheme'])) {
        return '';
    }

    return $parts['scheme'];
}

function defaulted(string $url): string
{
    return parse_url($url)['scheme'] ?? '';
}

/** @param array{name: string, size?: int}|false $entry */
function always(array|false $entry): string
{
    return $entry['name'];
}

/** @param array{name: string, size?: int}|false $entry */
function sometimes(array|false $entry): int
{
    return $entry['size'];
}

/** @param array{name: string, size?: int}|null $entry */
function missing(?array $entry): int
{
    return $entry['size'];
}

/** @param array{name: string, size?: int}|int $entry */
function number(array|int $entry): int
{
    return $entry['size'];
}

/** @param array{name: string}|false $entry */
function unknown(array|false $entry): mixed
{
    return $entry['other'];
}

/** @param list<string>|false $entries */
function listed(array|false $entries): string
{
    return $entries[1];
}

function failure(false $entry): mixed
{
    return $entry['name'];
}

function neither(?int $count): mixed
{
    return $count['total'];
}
