<?php

namespace WrittenSince;

function escaped(int $x)
{
    $read = function () use (&$x) {
        return $x;
    };
    $all = [$read];
    $x = 'text';
    $found = $all[0]();

    return $found;
}

function askedFor(int $x)
{
    $read = function () use (&$x) {
        return $x;
    };
    $x = 1.5;
    $made = isset($read);
    $found = $read();

    return [$made, $found];
}

function repeated()
{
    $x = 1;
    $found = [];
    for ($i = 0; $i < 3; $i++) {
        $read = function () use (&$x) {
            return $x;
        };
        $found[] = $read;
        $x = 'text';
    }
    $first = $found[0]();

    return $first;
}

function unwritten(int $x)
{
    $read = function () use (&$x) {
        return $x;
    };
    $all = [$read];
    $found = $all[0]();

    return $found;
}

function given(callable $run)
{
    $x = 1;
    $run(function () use (&$x) {
        $seen = $x;

        return $seen;
    });
    $x = 'text';

    return $x;
}

function givenAtOnce()
{
    $x = 1;
    $all = array_map(function () use (&$x) {
        $seen = $x;

        return $seen;
    }, [1]);
    $x = 'text';

    return $all;
}
