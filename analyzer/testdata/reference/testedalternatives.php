<?php

namespace TestedAlternatives;

function alternatives(mixed $a): void
{
    if (isset($a['v']) && is_string($a['v']['k'])) {
        echo $a['v']['k'];
    } elseif (isset($a['v']) && is_int($a['v']['k'])) {
        echo $a['v']['k'];
    }
}

/** @param array<string, array<string, string|int>> $a */
function negated(array $a): int
{
    if (!isset($a['v']) || !is_string($a['v']['k'])) {
        return isset($a['v']) ? $a['v']['k'] : 1;
    }
    return 1;
}

/** @param array<string, array<string, string|int>> $a */
function typed(array $a): int
{
    if (isset($a['v']) && is_string($a['v']['k'])) {
        return 0;
    }
    if (isset($a['v'])) {
        return $a['v']['k'];
    }
    return 1;
}

/** @param array<string, string|int> $b */
function related(mixed $a, array $b): int
{
    if (is_int($a) && is_string($b['k'])) {
        return 0;
    }
    if (is_int($a)) {
        return $b['k'];
    }
    return 1;
}

/** @param array<string, string|int> $b */
function byClass(object $a, array $b): int
{
    if ($a instanceof \Countable && is_string($b['k'])) {
        return 0;
    }
    if ($a instanceof \Countable) {
        return $b['k'];
    }
    return 1;
}

/** @param array<string, string|int> $b */
function otherwise(mixed $a, array $b): int
{
    if (is_int($a) && is_string($b['k'])) {
        return 0;
    }
    if (is_string($a)) {
        return $b['k'];
    }
    return $b['k'];
}

/** @param array<string, array<string, string|int>> $a */
function rewritten(array $a): int
{
    if (isset($a['v']) && is_string($a['v']['k'])) {
        return 0;
    }
    $a['v'] = ['k' => random_int(0, 1) === 1 ? 'x' : 1];
    if (isset($a['v'])) {
        return $a['v']['k'];
    }
    return 1;
}

/** @param array<string, array<string, string|int>> $a */
function rewrittenBeneath(array $a, string $k): int
{
    if (isset($a['v']) && is_string($a['v']['k'])) {
        return 0;
    }
    $a['v'][$k] = 'x';
    if (isset($a['v'])) {
        return $a['v']['k'];
    }
    return 1;
}

/** @param array<string, array<string, string|int>> $a */
function several(array $a): int
{
    if (isset($a['v'], $a['w']) && is_string($a['v']['k'])) {
        return 0;
    }
    if (isset($a['v'])) {
        return $a['v']['k'];
    }
    return 1;
}

/** @param list<array<string, array<string, string|int>>> $rows */
function repeated(array $rows): int
{
    $sum = 0;
    foreach ($rows as $a) {
        if (isset($a['v']) && is_string($a['v']['k'])) {
            continue;
        }
        if (isset($a['v'])) {
            $sum += $a['v']['k'];
        }
    }
    return $sum;
}

function asserted(mixed $a, ?string $s): void
{
    if (isset($a['v']) && \assert(is_string($a['v']['k']))) {
        echo $a['v']['k'];
    }
    if (assert($s !== null)) {
        echo strlen($s);
    }
}
