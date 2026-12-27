<?php
namespace Agreed\LambdasAtOnce;

/** @param callable(): mixed $c */
function now(callable $c): void { $c(); }

/**
 * @param callable(): mixed $c
 * @param-later-invoked-callable $c
 */
function later(callable $c): void { $c(); }

final class A
{
    public ?int $p = null;

    /** @param callable(): mixed $c */
    public function run(callable $c): void { $c(); }

    /** @param callable(): mixed $c
     * @param-immediately-invoked-callable $c */
    public function runNow(callable $c): void { $c(); }

    public function reset(): void { $this->p = null; }

    /** @param list<int> $l */
    public function m(array $l, self $o): void
    {
        if ($this->p === null || $o->p === null) {
            return;
        }
        now(fn () => \Agreed\shown($this->p));
        later(fn () => \Agreed\shown($this->p));
        $this->run(fn () => \Agreed\shown($this->p));
        $o->runNow(fn () => \Agreed\shown($this->p));
    }

    /** @param list<int> $l */
    public function n(array $l, self $o): void
    {
        if ($this->p === null || $o->p === null) {
            return;
        }
        now(fn () => \Agreed\shown($o->p));
    }

    /** @param list<int> $l */
    public function w(array $l): void
    {
        if ($this->p === null) {
            return;
        }
        array_map(function (int $x): void { \Agreed\shown($this->p); $this->reset(); \Agreed\shown($this->p); }, $l);
        \Agreed\shown($this->p);
        if ($this->p === null) {
            return;
        }
        (function (): void { \Agreed\shown($this->p); })();
    }

    public function x(): void
    {
        if ($this->p === null) {
            return;
        }
        (fn () => \Agreed\shown($this->p))();
    }
}
