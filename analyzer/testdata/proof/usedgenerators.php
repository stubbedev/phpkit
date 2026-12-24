<?php

namespace UsedGenerators;

/** @return \Generator<int, int> */
function gen(): \Generator
{
    yield 1;
    yield 2;
}

function twice(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    foreach ($g as $v) {
        echo $v;
    }
}

function copied(): void
{
    $g = gen();
    echo count(iterator_to_array($g));
    echo count([...$g]);
}

function unpacked(): void
{
    $g = gen();
    echo max(...$g);
    echo iterator_count($g);
}

function aliased(): void
{
    $g = gen();
    $h = $g;
    foreach ($h as $v) {
        echo $v;
    }
    foreach ($g as $v) {
        echo $v;
    }
}

function advancedByHand(): void
{
    $g = gen();
    $g->next();
    $g->rewind();
}

function inLoop(int $n): void
{
    $g = gen();
    while ($n-- > 0) {
        foreach ($g as $v) {
            echo $v;
        }
    }
}

function oneBranch(bool $b): void
{
    $g = gen();
    if ($b) {
        foreach ($g as $v) {
            echo $v;
        }
    }
    foreach ($g as $v) {
        echo $v;
    }
}

/** @return \Generator<int, int> */
function delegated(): \Generator
{
    $g = gen();
    yield from $g;
    foreach ($g as $v) {
        echo $v;
    }
}

final class Holder
{
    /** @var \Generator<int, int> */
    private \Generator $g;

    public function __construct()
    {
        $this->g = gen();
    }

    public function run(): void
    {
        foreach ($this->g as $v) {
            echo $v;
        }
        foreach ($this->g as $v) {
            echo $v;
        }
    }
}

// silent from here
function once(): void
{
    foreach (gen() as $v) {
        echo $v;
    }
    foreach (gen() as $v) {
        echo $v;
    }
}

function assignedAgain(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
}

function firstOnly(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
        break;
    }
    foreach ($g as $v) {
        echo $v;
    }
}

function manual(): void
{
    $g = gen();
    while ($g->valid()) {
        echo $g->current();
        $g->next();
    }
    echo $g->valid() ? 'a' : 'b';
}

/** @param \ArrayIterator<int, int> $i */
function rewindable(\ArrayIterator $i): void
{
    foreach ($i as $v) {
        echo $v;
    }
    foreach ($i as $v) {
        echo $v;
    }
}

function freshInLoop(int $n): void
{
    while ($n-- > 0) {
        $g = gen();
        foreach ($g as $v) {
            echo $v;
        }
    }
}

function either(bool $b): void
{
    $g = gen();
    if ($b) {
        foreach ($g as $v) {
            echo $v;
        }
        return;
    }
    foreach ($g as $v) {
        echo $v;
    }
}

function guarded(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    try {
        foreach ($g as $v) {
            echo $v;
        }
    } catch (\Exception) {
    }
}

/** @throws \Exception */
function declared(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    foreach ($g as $v) {
        echo $v;
    }
}

function branched(bool $b): string
{
    $g = gen();
    $x = $b ? iterator_to_array($g) : [];
    return implode(',', $x) . (iterator_to_array(gen()) ? 'a' : 'b');
}

/** @return \Generator<int, int> */
function delegatedTwice(): \Generator
{
    $g = gen();
    yield from $g;
    yield from $g;
}

/** @return \Generator<int, int> */
function delegatedAdvanced(): \Generator
{
    $g = gen();
    $g->next();
    yield from $g;
}

final class Reused
{
    /** @var \Generator<int, int> */
    private \Generator $g;

    public function __construct()
    {
        $this->g = gen();
    }

    private function renew(): void
    {
        $this->g = gen();
    }

    public function renewed(): void
    {
        foreach ($this->g as $v) {
            echo $v;
        }
        $this->renew();
        foreach ($this->g as $v) {
            echo $v;
        }
    }

    public function assigned(self $other): void
    {
        foreach ($other->g as $v) {
            echo $v;
        }
        $other = new self();
        foreach ($other->g as $v) {
            echo $v;
        }
    }

    public function unset(): void
    {
        $g = gen();
        iterator_to_array($g);
        unset($g);
        $g = gen();
        iterator_to_array($g);
    }
}

/** @param list<\Generator<int, int>> $all */
function each(array $all): void
{
    foreach ($all as $g) {
        foreach ($g as $v) {
            echo $v;
        }
    }
}

/** @param list<\Generator<int, int>> $all */
function eachOffset(array $all): void
{
    for ($i = 0; $i < count($all); $i++) {
        foreach ($all[$i] as $v) {
            echo $v;
        }
    }
}

function renew(\Generator &$g): void
{
    $g = gen();
}

function byReference(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    renew($g);
    foreach ($g as $v) {
        echo $v;
    }
}

function perClosure(): void
{
    $g = gen();
    $f = function () use (&$g): void {
        $g = gen();
    };
    foreach ($g as $v) {
        echo $v;
    }
    $f();
    foreach ($g as $v) {
        echo $v;
    }
}

function eitherOne(bool $b): void
{
    $g = $b ? gen() : new \ArrayIterator([1]);
    foreach ($g as $v) {
        echo $v;
    }
    if ($g instanceof \Generator) {
        return;
    }
    foreach ($g as $v) {
        echo $v;
    }
}

function byAlias(): void
{
    $g = gen();
    $h = &$g;
    foreach ($g as $v) {
        echo $v;
    }
    $h = gen();
    foreach ($g as $v) {
        echo $v;
    }
}

function capturedByValue(): void
{
    $g = gen();
    $f = function () use ($g): void {
        echo $g->current();
    };
    foreach ($g as $v) {
        echo $v;
    }
    $f();
    foreach ($g as $v) {
        echo $v;
    }
}
