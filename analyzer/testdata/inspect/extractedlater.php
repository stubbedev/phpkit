<?php

namespace Inspect\ExtractedLater;

/** @param array<string, mixed> $data */
function calledBefore(int $x, array $data): void
{
    (function () use (&$x): void {
        $inside = $x;
        $x = 2;
    })();
    $between = $x;
    extract($data);
    $after = $x;
}

/** @param array<string, mixed> $data */
function calledAfter(int $x, array $data): void
{
    extract($data);
    (function () use (&$x): void {
        $inside = $x;
    })();
}

/** @param array<string, mixed> $data */
function calledInLoop(int $x, array $data): void
{
    for ($i = 0; $i < 2; $i++) {
        (function () use (&$x): void {
            $inside = $x;
        })();
        extract($data);
    }
}

/** @param array<string, mixed> $data */
function calledAgain(int $x, array $data): void
{
    $times = 0;
    again:
    (function () use (&$x): void {
        $inside = $x;
    })();
    extract($data);
    if ($times++ < 1) {
        goto again;
    }
}

/** @param array<string, mixed> $data */
function mapped(int $x, array $data): void
{
    array_map(function (int $step) use (&$x): int {
        $inside = $x;

        return $x += $step;
    }, [1, 2]);
    extract($data);
}

/** @param array<string, mixed> $data */
function extractedInCall(int $x, array $data): void
{
    (function (int $count) use (&$x): void {
        $inside = $x;
    })(extract($data));
}

function assignedInCall(int $x): void
{
    (function (string $given) use (&$x): void {
        $inside = $x;
    })($x = 'text');
    $after = $x;
}

function assignedInBoth(int $x): void
{
    (function (string $given) use (&$x): void {
        $inside = $x;
        $x = 1.5;
    })($x = 'text');
    $after = $x;
}

/** @param array<string, mixed> $data */
function generated(int $x, array $data): void
{
    $values = (function () use (&$x): \Generator {
        $inside = $x;
        yield $inside;
    })();
    extract($data);
    foreach ($values as $value) {
        $seen = $value;
    }
}

/** @param array<string, mixed> $data */
function held(int $x, array $data): void
{
    $read = function () use (&$x): mixed {
        $inside = $x;

        return $inside;
    };
    extract($data);
    $read();
}

/** @param array<string, mixed> $data */
function nested(int $x, array $data): void
{
    $read = (function () use (&$x): \Closure {
        return function () use (&$x): mixed {
            $inside = $x;

            return $inside;
        };
    })();
    extract($data);
    $read();
}

function named(int $x): void
{
    (function () use (&$x): void {
        $inside = $x;
    })();
    $name = 'x';
    $$name = 'text';
    $after = $x;
}

/** @return array<string, mixed> */
function taken(int $x): array
{
    (function () use (&$x): void {
        $inside = $x;
    })();

    return compact('x');
}

$data = ['x' => 'text', 'data' => ['x' => 'text']];
calledBefore(1, $data);
calledAfter(1, $data);
calledInLoop(1, $data);
calledAgain(1, $data);
mapped(1, $data);
extractedInCall(1, $data);
assignedInCall(1);
assignedInBoth(1);
generated(1, $data);
held(1, $data);
nested(1, $data);
named(1);
taken(1);
