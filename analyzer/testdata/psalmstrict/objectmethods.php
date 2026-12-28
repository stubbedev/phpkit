<?php

namespace PsalmStrict\ObjectMethods;

final class Log
{
    /** @var object|null */
    public $last;
    public ?object $native = null;

    public function run(?object $o, object $p): void
    {
        echo gettype($o->a());
        echo gettype($p->a());
        echo gettype($this->last->b());
        echo gettype($this->native?->c());
        if ($p instanceof \Countable) {
            echo $p->count();
        }
        if (method_exists($p, 'd')) {
            echo gettype($p->d());
        }
        if ($o !== null && method_exists($o, 'd')) {
            echo gettype($o->d());
        }
    }
}
