<?php

namespace CopiedLocals;

class U
{
    public int $n = 0;
}

function copies(?U $other): int
{
    $filtered = $other;
    if ($other !== null && $filtered !== null) {
        return 1;
    }

    return 2;
}

function reads(?U $other): int
{
    $filtered = $other;
    if ($other === null) {
        return 0;
    }

    return $filtered->n;
}

function rewritten(?U $other): int
{
    $filtered = $other;
    $other = new U();
    if ($other !== null) {
        return $filtered->n;
    }

    return 1;
}

function rewrittenCopy(?U $other): int
{
    $filtered = $other;
    if (rand(0, 1) === 1) {
        $filtered = null;
    }
    if ($other === null) {
        return 0;
    }

    return $filtered->n;
}

function looped(?U $other): int
{
    $filtered = $other;
    while (rand(0, 1) === 1) {
        if ($other === null) {
            return 0;
        }
        $n = $filtered->n;
        $other = rand(0, 1) === 1 ? null : new U();
    }

    return 1;
}

function referred(?U $other): int
{
    $filtered = $other;
    $r = &$other;
    $r = new U();
    if ($other === null) {
        return 0;
    }

    return $filtered->n;
}

/** @param list<string> $l */
function lists(array $l): string
{
    $m = $l;
    $m[] = 'a';
    if ($l === []) {
        return '';
    }
    $k = $l;
    if ($l !== []) {
        return $k[0] . $m[0];
    }

    return '';
}
