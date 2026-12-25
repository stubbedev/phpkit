<?php

namespace UnknownObjects;

class Known
{
    const K = 1;
    public static int $p = 1;
    public static function m(): int { return 1; }
}

function unknown(Lost $lost, Lost|Known $either, ?Lost $nullable): void
{
    $lost::m();
    echo $lost::$p;
    echo $lost::K;
    echo $lost::class;
    new $lost();
    $lost::$p = 1;
    $name = 'm';
    $lost::$name();
    echo $lost::$$name;
    echo $either::K;
    echo $nullable::K;
    if ($either instanceof $lost) {
        echo 1;
    }
}

/** @param class-string<Lost> $class */
function strings(string $class): void
{
    $class::m();
    echo $class::$p;
    echo $class::K;
    new $class();
}

function guarded(Lost $lost): void
{
    if (class_exists(Lost::class)) {
        $lost::m();
        echo $lost::$p;
        echo $lost::K;
        new $lost();
    }
}

class Holder
{
    public Lost $lost;

    public function read(Known $known): void
    {
        $this->lost::m();
        $known::m();
        echo $known::K, $known::$p, $known::class;
    }
}
