<?php

namespace Rebound;

use function PHPStan\dumpType;

class Other
{
    private int $n = 0;
    public int $open = 0;
}

class Binds
{
    public int $own = 0;

    public function all(mixed $any, Other $other, ?Other $maybe, object $some, string $class): void
    {
        \Closure::bind(function () { dumpType($this); echo $this->open; echo $this->n; }, $other)();
        \Closure::bind(function () { dumpType($this); echo $this->n; }, $other, $other)();
        \Closure::bind(function () { dumpType($this); echo $this->n; }, $other, Other::class)();
        \Closure::bind(function () { dumpType($this); echo $this->open; }, $other, $class)();
        \Closure::bind(function () { dumpType($this); }, $maybe, Other::class);
        \Closure::bind(function () { dumpType($this); }, $some)();
        \Closure::bind(function () { dumpType($this); }, $any)();
        \Closure::bind(function () { dumpType($this); }, $any, $any)();
        \Closure::bind(function () { dumpType($this); }, $this)();
        \Closure::bind(function () { dumpType(1); }, null, $class)();
        \Closure::bind(function () { dumpType(1); }, null)();
    }

    public static function none(mixed $any): void
    {
        \Closure::bind(function () { dumpType($this); echo $this->own; }, new self)();
        \Closure::bind(function () { $this->options['exceptions'] = false; }, $any, $any)();
    }
}
