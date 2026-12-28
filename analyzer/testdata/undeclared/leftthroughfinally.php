<?php

namespace Undeclared\LeftThroughFinally;

function mayFail(bool $fails): int
{
    if ($fails) {
        throw new \RuntimeException('failed');
    }

    return 1;
}

function thrownOn(bool $fails)
{
    $state = [];
    try {
        try {
            $before = $state;
            $state = 'started';
            mayFail($fails);
        } finally {
            $left = $state;
            $state = 1.5;
        }
    } catch (\RuntimeException $e) {
        $seen = $state;
    }

    return [$state, $left, $before, $seen ?? null];
}

function thrownThroughTwo(bool $fails)
{
    $steps = [];
    try {
        try {
            try {
                mayFail($fails);
            } finally {
                $steps[] = 'inner';
            }
        } finally {
            $steps[] = 'outer';
        }
    } catch (\RuntimeException $e) {
        $steps[] = 0;
    }

    return $steps;
}

function goneOn(int $most)
{
    $last = 'none';
    $rounds = 0;
    while ($rounds++ < $most) {
        $before = $last;
        try {
            if ($rounds !== 7) {
                continue;
            }
        } finally {
            $last = $rounds;
        }
        $last = false;
    }

    return [$last, $before ?? null];
}

function brokenOff(int $most)
{
    $held = null;
    foreach ([1, 2, 3] as $n) {
        try {
            $held = 'open';
            if ($n > $most) {
                break;
            }
        } finally {
            $held = ['closed', $held, $n];
        }
        $held = 0;
    }

    return $held;
}

function brokenOffTwice(bool $early)
{
    $held = null;
    foreach ([1, 2] as $n) {
        foreach (['a', 'b'] as $m) {
            try {
                try {
                    if ($early) {
                        break 2;
                    }
                    $held = $m;
                } finally {
                    $inner = $held;
                    $held = 2.5;
                }
            } finally {
                $outer = $held;
                $held = [$outer];
            }
        }
        $held = $n;
    }

    return [$held, $inner, $outer];
}

function returnedThroughTwo(bool $early, array &$log)
{
    $state = 'new';
    try {
        try {
            if ($early) {
                return 'early';
            }
            $state .= 'late';
        } finally {
            $left = $state;
            $state = 1;
        }
    } finally {
        $log[] = [$state, $left];
    }

    return $state;
}

function keptByReturning(bool $fails)
{
    foreach ([1, 2] as $n) {
        try {
            mayFail($fails);
        } finally {
            if ($n === 1) {
                continue;
            }
            break;
        }
    }

    return $n;
}
