<?php

namespace App\MatchCover;

/** @param 1|2|3 $value */
function inCatch(int $value): int
{
    try {
        $result = 0;
    } catch (\UnhandledMatchError $e) {
        $result = match ($value) {
            1 => 1,
            2 => 2,
        };
    }
    return $result;
}

/** @param 1|2|3 $value */
function inFinally(int $value): int
{
    $result = 0;
    try {
        $result = 1;
    } catch (\UnhandledMatchError $e) {
    } finally {
        $result = match ($value) {
            1 => 1,
            2 => 2,
        };
    }
    return $result;
}

/** @param 1|2|3 $value */
function inClosure(int $value): int
{
    try {
        $f = function () use ($value): int {
            return match ($value) {
                1 => 1,
                2 => 2,
            };
        };
        return $f();
    } catch (\UnhandledMatchError $e) {
        return 0;
    }
}

/** @param 1|2|3 $value */
function inArrow(int $value): int
{
    try {
        $f = fn (): int => match ($value) {
            1 => 1,
            2 => 2,
        };
        return $f();
    } catch (\UnhandledMatchError $e) {
        return 0;
    }
}

/**
 * @param 1|2|3 $value
 * @throws \UnhandledMatchError
 */
function taggedClosure(int $value): int
{
    $f = function () use ($value): int {
        return match ($value) {
            1 => 1,
            2 => 2,
        };
    };
    return $f();
}

/**
 * @param 1|2|3 $value
 * @throws \UnhandledMatchError
 */
function taggedArrow(int $value): int
{
    $f = fn (): int => match ($value) {
        1 => 1,
        2 => 2,
    };
    return $f();
}

/** @param 1|2|3 $value */
function closureInCatch(int $value): int
{
    try {
        $result = 0;
    } catch (\UnhandledMatchError $e) {
        $f = function () use ($value): int {
            return match ($value) {
                1 => 1,
                2 => 2,
            };
        };
        $result = $f();
    }
    return $result;
}
