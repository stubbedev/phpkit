<?php

namespace App\LaterDeprecated;

function closed(\CurlHandle $handle): void
{
    curl_close($handle);
}

function collated(string $a, string $b): int
{
    return strcoll($a, $b);
}

/** @return list<int> */
function flags(): array
{
    return [SORT_LOCALE_STRING, \PDO::MYSQL_ATTR_FOUND_ROWS];
}

function wrapped(\stdClass $object): int
{
    return count(new \ArrayObject($object));
}

/** @param array<string, int> $values */
function copied(array $values): int
{
    return count(new \ArrayObject($values));
}

/** @param \SplObjectStorage<\stdClass, int> $storage */
function attached(\SplObjectStorage $storage, \stdClass $object): void
{
    $storage->attach($object);
}

/**
 * @param list<int|string> $values
 * @return list<bool>
 */
function mapped(array $values): array
{
    return array_map('is_long', $values);
}

/** @param resource|\CurlHandle $handle */
function guarded($handle): void
{
    if (PHP_VERSION_ID < 80000 && \is_resource($handle)) {
        curl_close($handle);
    }
}

function chosen(string $a, string $b): int
{
    $php86 = version_compare(PHP_VERSION, '8.6.0', '>=');
    $compare = fn (): int => $php86 ? strcmp($a, $b) : strcoll($a, $b);

    return $compare();
}

function lengthOf(string $text): int
{
    return strlen($text);
}
