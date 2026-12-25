<?php

declare(strict_types=1);

namespace StaticFetches;

class Known
{
    public static int $q = 1;
    public static int $late;
    public static ?int $empty = null;
}

final class Sealed
{
    public static int $q = 1;
}

function undeclared(Known $o): int
{
    try {
        $x = $o::$absent;
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

function undeclaredByName(): int
{
    try {
        $x = Known::$absent;
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

function any(object $o): int
{
    try {
        $x = $o::$q;
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

/** @param class-string $c */
function anyClass(string $c): int
{
    try {
        $x = $c::$q;
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

function uninitialised(): int
{
    try {
        $x = Known::$late;
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

function declared(Known $o): int
{
    try {
        $x = $o::$q;
    } catch (\Error $e) {
        return 1;
    }
    try {
        $x = Known::$empty;
    } catch (\Error $e) {
        return 1;
    }
    try {
        $x = Sealed::$q;
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

function tested(object $o): int
{
    try {
        $x = $o::$q ?? null;
    } catch (\Error $e) {
        return 1;
    }
    try {
        $x = isset($o::$q);
    } catch (\Error $e) {
        return 1;
    }
    return 2;
}

function exceptions(object $o): int
{
    try {
        try {
            $x = $o::$q;
        } catch (\Exception $e) {
            return 1;
        }
    } catch (\Error $e) {
        return 3;
    }
    return 2;
}

/**
 * @throws \Error
 */
function throwing(object $o): int
{
    return is_int($o::$q) ? $o::$q : 0;
}

/**
 * @throws \Error
 */
function harmless(): int
{
    return Known::$q;
}
