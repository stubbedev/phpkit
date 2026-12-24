<?php

namespace CallableNames;

final class Closed
{
    public static function make(): int
    {
        return 1;
    }

    public function inst(): int
    {
        return 1;
    }
}

class Open
{
    public static function make(): int
    {
        return 1;
    }
}

function own(): void
{
}

/** @param callable-string $name */
function mayBe(string $name): void
{
    if ($name === 'trim') {
        echo 1;
    }
    if ($name === 'TRIM') {
        echo 2;
    }
    if ($name === '\trim') {
        echo 3;
    }
    if ($name === 'CallableNames\own') {
        echo 4;
    }
    if ($name === 'CallableNames\Closed::make') {
        echo 5;
    }
    if ($name === 'CallableNames\Open::other') {
        echo 6;
    }
    if ($name === 'CallableNames\Gone::make') {
        echo 7;
    }
    if (in_array($name, ['no_such_function', 'trim'], true)) {
        echo 8;
    }
    if (!in_array($name, ['preg_filter', 'preg_replace'], true)) {
        echo 9;
    }
}

/** @param callable-string $name */
function never(string $name): void
{
    if ($name === 'no_such_function') {
        echo 1;
    }
    if ($name === '') {
        echo 2;
    }
    if ($name === '12') {
        echo 3;
    }
    if ($name === 'CallableNames\Closed::inst') {
        echo 4;
    }
    if ($name === 'CallableNames\Closed::nothing') {
        echo 5;
    }
    if (in_array($name, ['no_such_a', 'no_such_b'], true)) {
        echo 6;
    }
}

/** @param callable-string $name */
function arms(string $name): int
{
    return match ($name) {
        'trim', 'rtrim' => 1,
        'no_such_function' => 2,
        default => 3,
    };
}

/** @param callable-string $name */
function wants(string $name): void
{
    echo $name;
}

function gives(): void
{
    wants('trim');
    wants('CallableNames\Closed::make');
    wants('no_such_function');
    wants('CallableNames\Closed::inst');
}
