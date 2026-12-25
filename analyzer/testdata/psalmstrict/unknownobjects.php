<?php

namespace App\UnknownObjects;

class Known
{
    const K = 1;
    public static int $p = 1;
    public static function m(): int { return 1; }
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
