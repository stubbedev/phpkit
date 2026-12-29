<?php

declare(strict_types=1);

namespace CalledOnObjects;

use Generator;

final class Counter
{
    public int $n = 0;

    public int $other = 0;

    public function add(): void
    {
        $this->n++;
    }

    public function aside(): void
    {
        $this->other++;
    }

    public function read(): int
    {
        return $this->n;
    }

    /** @return Generator<int, int> */
    public function each(): Generator
    {
        $this->n = 1;
        yield 1;
    }

    /** @return Generator<int, int> */
    public function quietly(): Generator
    {
        yield 1;
        $this->other = 1;
    }

    public function ownNamed(): bool
    {
        $this->n = 0;
        array_map([$this, 'add'], [1]);

        return $this->n === 0;
    }

    public function ownHeld(): bool
    {
        $f = [$this, 'add'];
        $this->n = 0;
        $f();

        return $this->n === 0;
    }

    public function ownFirstClass(): bool
    {
        $f = $this->add(...);
        $this->n = 0;
        $f();

        return $this->n === 0;
    }

    public function ownIterated(): bool
    {
        $each = $this->each();
        $this->n = 0;
        foreach ($each as $one) {
        }

        return $this->n === 0;
    }

    public function keepsOwn(): bool
    {
        $f = $this->aside(...);
        $this->n = 0;
        $f();

        return $this->n === 0;
    }
}

function ownNamed(): bool
{
    return (new Counter())->ownNamed();
}

function ownHeld(): bool
{
    return (new Counter())->ownHeld();
}

function ownFirstClass(): bool
{
    return (new Counter())->ownFirstClass();
}

function ownIterated(): bool
{
    return (new Counter())->ownIterated();
}

function held(): bool
{
    $on = new Counter();
    $f = [$on, 'add'];
    $on->n = 0;
    $f();

    return $on->n === 0;
}

function given(): bool
{
    $on = new Counter();
    $f = [$on, 'add'];
    $on->n = 0;
    call_user_func($f);

    return $on->n === 0;
}

function firstClass(): bool
{
    $on = new Counter();
    $f = $on->add(...);
    $on->n = 0;
    $f();

    return $on->n === 0;
}

function iterated(): bool
{
    $on = new Counter();
    $each = $on->each();
    $on->n = 0;
    foreach ($each as $one) {
    }

    return $on->n === 0;
}

function iteratedClosure(): bool
{
    $on = new Counter();
    $each = (static function () use ($on): Generator {
        $on->n = 1;
        yield 1;
    })();
    $on->n = 0;
    foreach ($each as $one) {
    }

    return $on->n === 0;
}

function calledWith(): bool
{
    $on = new Counter();
    $f = static fn (Counter $given) => $given->add();
    $on->n = 0;
    $f($on);

    return $on->n === 0;
}

function writtenWith(): bool
{
    $on = new Counter();
    $f = static function (Counter $given): void {
        $given->n = 2;
    };
    $on->n = 0;
    $f($on);

    return $on->n === 0;
}

function keepsOwn(): bool
{
    return (new Counter())->keepsOwn();
}

function keepsFirstClass(): bool
{
    $on = new Counter();
    $f = $on->aside(...);
    $on->n = 0;
    $f();

    return $on->n === 0;
}

function keepsRead(): bool
{
    $on = new Counter();
    $f = [$on, 'read'];
    $on->n = 0;
    $f();

    return $on->n === 0;
}

function keepsIterated(): bool
{
    $on = new Counter();
    $each = $on->quietly();
    $on->n = 0;
    foreach ($each as $one) {
    }

    return $on->n === 0;
}

function keepsCalledWith(): bool
{
    $on = new Counter();
    $f = static fn (Counter $given): int => $given->read();
    $on->n = 0;
    $f($on);

    return $on->n === 0;
}
