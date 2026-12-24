<?php

namespace RelatedParts;

/** @return array{string, 'cli'|'config'}|null */
function version(): ?array
{
    return rand(0, 1) === 1 ? ['a', 'cli'] : null;
}

function spread(): int
{
    [$version, $source] = version() ?? [null, null];
    if ($version !== null && $source !== null) {
        return 1;
    }

    return 2;
}

function falls(): string
{
    [$version, $source] = version() ?? [null, null];
    if ($version === null) {
        return $source === null ? 'a' : 'b';
    }

    return $source;
}

/** @param array{ok: true, value: int}|array{ok: false, error: string} $r */
function result(array $r): int
{
    ['ok' => $ok] = $r;

    return $ok ? 1 : 2;
}

/** @param array{true, int}|array{false, string} $r */
function tagged(array $r): int
{
    [$ok, $value] = $r;
    if ($ok) {
        return $value;
    }

    return strlen($value);
}

/** @param array{true, int}|array{false, string} $r */
function keyed(array $r): int
{
    [0 => $ok, 1 => $value] = $r;
    if (!$ok) {
        return strlen($value);
    }

    return $value;
}

/** @param array{true, int}|array{false, string} $r */
function rewritten(array $r, string $s): int
{
    [$ok, $value] = $r;
    $value = $s;
    if ($ok) {
        return $value;
    }

    return 1;
}

/** @param array{true, int}|array{false, string} $r */
function flipped(array $r): int
{
    [$ok, $value] = $r;
    $ok = !$ok;
    if ($ok) {
        return $value;
    }

    return 1;
}

/** @param array{true, int}|array{false, string}|array{bool, null} $r */
function overlapping(array $r): int
{
    [$ok, $value] = $r;
    if ($ok) {
        return $value;
    }

    return 1;
}

/** @param array{true, int}|array{false, string} $r */
function twice(array $r): int
{
    [$value, $value] = $r;

    return $value;
}

/** @param list<array{true, int}|array{false, string}> $rs */
function looped(array $rs): int
{
    foreach ($rs as [$ok, $value]) {
        if ($ok) {
            return $value;
        }
    }

    return 1;
}
