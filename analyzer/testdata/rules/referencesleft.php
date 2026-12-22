<?php

namespace Rules\Ends;

/** @param-out int $i */
function maybe(string &$i, bool $b): void
{
    if ($b) {
        $i = 1;
    }
}

/** @param-out int $i */
function branches(string &$i, bool $b): void
{
    if ($b) {
        $i = 1;
    } else {
        echo 1;
    }
}

/** @param-out int $i */
function afterwards(string &$i, bool $b): void
{
    if ($b) {
        $i = 1;
    }
    echo 'x';
}

/** @param-out int $i */
function returned(string &$i, bool $b): int
{
    if ($b) {
        return 1;
    }

    return 2;
}

/** @param-out int $i */
function loops(string &$i, array $b): void
{
    foreach ($b as $x) {
        echo $x;
    }
}

/** @param-out int $i */
function looped(string &$i, array $b): void
{
    foreach ($b as $x) {
        $i = 5;
    }
}

/** @param-out int $i */
function matched(string &$i, array $b): void
{
    preg_match('/a/', 'b', $i);
}

/** @param-out int $i */
function narrowed(string|int &$i): void
{
    if (is_string($i)) {
        throw new \Exception();
    }
}

/** @param-out int $i */
function narrowedReturn(string|int &$i): void
{
    if (is_string($i)) {
        $i = 1;
    }
}

/** @param-out int $i */
function tried(string &$i): void
{
    try {
        $i = 1;
    } finally {
        echo 1;
    }
}

/** @param-out int $i */
function switched(string &$i, int $x): void
{
    switch ($x) {
        case 1:
            $i = 1;
            break;
        case 2:
            echo 2;
    }
}

/** @param-out int $i */
function unsets(string &$i): void
{
    unset($i);
}

/** @param-out int $i */
function closing(string &$i): void
{
    $f = function () use (&$i) {
        $i = 1;
    };
    $f();
}

/** @param-out int $i */
function passed(string &$i): void
{
    changes($i);
}

/** @param-out int $x */
function changes(mixed &$x): void
{
    $x = 1;
}

function stat(int &$i): void
{
    static $i = 'x';
    global $i;
}

function caught(int &$i): void
{
    try {
        changes($i);
    } catch (\Exception $i) {
    }
}

function refs(int &$i, array &$a, \stdClass &$o): void
{
    $x = 'a';
    $i = &$x;
    $o->foo = 1;
    foreach ($a as $k => &$i) {
        $i = 'x';
    }
    $a['x']['y'] = 1;
    $y = $i = 'z';
    if ($i = 'zz') {
        echo $y;
    }
    --$i;
    $i ??= 'q';
    [$a['k']] = [1];
}

/** @param list<string> $l */
function popped(array &$l): void
{
    array_push($l, 1);
    $l[0] = 1;
    unset($l[0]);
}
