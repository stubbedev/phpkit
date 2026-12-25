<?php

namespace RepeatedKeyTests;

/** @param array<string, int> $a */
function repeated(array $a, string $k): void
{
    if (array_key_exists($k, $a)) {
        if (array_key_exists($k, $a)) {
            echo $a[$k];
        }
    }
    if (array_key_exists('k', $a) && array_key_exists('k', $a)) {
        echo $a['k'];
    }
    if (array_key_exists($k, $a) === true) {
        echo array_key_exists($k, $a) ? 1 : 2;
    }
}

/** @param array<string, int> $a */
function guarded(array $a): void
{
    if (!array_key_exists('k', $a)) {
        return;
    }
    if (array_key_exists('k', $a)) {
        echo 1;
    }
}

/** @param array<string, int> $a */
function set(array $a): void
{
    if (isset($a['k']) && array_key_exists('k', $a)) {
        echo 1;
    }
    $a['z'] = 1;
    if (array_key_exists('z', $a)) {
        echo 1;
    }
}

/** @param array<string, int> $a */
function changed(array $a, string $k, string $l): void
{
    if (!array_key_exists($k, $a) && array_key_exists($k, $a)) {
        echo 1;
    }
    if (array_key_exists($k, $a)) {
        unset($a[$l]);
        if (array_key_exists($k, $a)) {
            echo 1;
        }
    }
    if (array_key_exists('k', $a)) {
        unset($a[$l]);
        if (array_key_exists('k', $a)) {
            echo 1;
        }
    }
    if (array_key_exists($k, $a)) {
        $k = $l;
        if (array_key_exists($k, $a)) {
            echo 1;
        }
    }
    if (array_key_exists('k', $a)) {
        emptied($a);
        if (array_key_exists('k', $a)) {
            echo 1;
        }
    }
    if (array_key_exists($k, $a) || array_key_exists($l, $a)) {
        if (array_key_exists($k, $a)) {
            echo 1;
        }
    }
}

/** @param array<string, int> $a
 * @param-out array<string, int> $a */
function emptied(array &$a): void
{
    $a = [];
}

/** @param array<string, int> $a */
function loops(array $a, string $k): void
{
    while (array_key_exists($k, $a)) {
        $k .= 'x';
    }
    while (array_key_exists('k', $a)) {
        unset($a['k']);
    }
    foreach (['a', 'b'] as $l) {
        if (array_key_exists($l, $a)) {
            echo 1;
        }
    }
}

function either(mixed $a, string $k): void
{
    if (is_array($a) && array_key_exists($k, $a) && !array_key_exists('x', $a)) {
        if (array_key_exists('x', $a)) {
            echo 1;
        }
    }
}

/** @param array<string, ?int> $a */
function nullable(array $a): void
{
    if (isset($a['k'])) {
        return;
    }
    if (array_key_exists('k', $a)) {
        echo 1;
    }
    echo $a['m'] ?? 'x';
    if (array_key_exists('m', $a)) {
        echo 1;
    }
    if (($a['n'] ?? null) === null && array_key_exists('n', $a)) {
        echo 1;
    }
    if (empty($a['o']) && array_key_exists('o', $a)) {
        echo 1;
    }
}

/** @param array<string, int> $a */
function removed(array $a, string $l): void
{
    if (isset($a['k'])) {
        unset($a[$l]);
        if (isset($a['k'])) {
            echo 1;
        }
        echo $a['k'] ?? 2;
    }
}

/** @param array<string, ?int> $a */
function readAsNull(array $a): void
{
    if ($a['k'] === null && array_key_exists('k', $a)) {
        echo 1;
    }
    if (!$a['l'] && array_key_exists('l', $a)) {
        echo 1;
    }
    if (!is_int($a['m']) && array_key_exists('m', $a)) {
        echo 1;
    }
    if (array_key_exists('n', $a) && array_key_exists('n', $a)) {
        echo 1;
    }
    if (is_int($a['o']) && array_key_exists('o', $a)) {
        echo 1;
    }
}
