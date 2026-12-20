<?php

namespace App\IndexedPaths;

final class Alias
{
    public function id(): string
    {
        return '';
    }
}

/** @param array<string, Alias> $aliases */
function resolve(array $aliases, string $name): string
{
    while (null !== $alias = $aliases[$name] ?? null) {
        $name = $alias->id();
    }
    return $name;
}

/** @param array<string, string|array<mixed>> $query */
function described(array $query): string
{
    $dsn = '';
    foreach (['sslmode', 'sslcert'] as $option) {
        if (\is_string($query[$option] ?? null) && '' !== $query[$option]) {
            $dsn .= $option . '=' . $query[$option];
        }
    }
    return $dsn;
}

/** @param list<string>|false $chars */
function quoted(array|false $chars, int $i): string
{
    if ('.' !== $chars[$i] || '.' !== ($chars[$i + 1] ?? '')) {
        return $chars[$i];
    }
    return '';
}

/** @param array<string, string> $bindings */
function bound(array $bindings, string|\Closure $abstract): string
{
    if (isset($bindings[$abstract])) {
        return $bindings[$abstract];
    }
    return '';
}

/** @param array<string, string|null> $values */
function reassigned(array $values, string $key): string
{
    if (isset($values[$key])) {
        $key = 'other';
        return $values[$key];
    }
    return '';
}
