<?php

namespace HandedGenerators;

/** @return \Generator<int, int> */
function gen(): \Generator
{
    yield 1;
    yield 2;
}

/** @param \Generator<int, int> $g */
function total(\Generator $g): int
{
    $n = 0;
    foreach ($g as $v) {
        $n = $v;
    }
    return $n;
}

/** @param iterable<int, int> $g */
function totalOf(iterable $g): int
{
    $n = 0;
    foreach ($g as $v) {
        $n = $v;
    }
    return $n;
}

/** @param \Generator<int, int> $g */
function through(\Generator $g): int
{
    return total($g);
}

/** @param \Generator<int, int> $g */
function peek(\Generator $g): int
{
    return $g->valid() ? $g->current() : 0;
}

/** @param \Generator<int, int> $g */
function step(\Generator $g): void
{
    $g->next();
}

function afterCall(): void
{
    $g = gen();
    echo total($g);
    foreach ($g as $v) {
        echo $v;
    }
}

function calledTwice(): void
{
    $g = gen();
    echo total($g);
    echo total($g);
}

function calledUsed(): void
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    echo totalOf($g);
}

function calledThrough(): void
{
    $g = gen();
    echo through($g);
    echo through($g);
}

function stepped(): void
{
    $g = gen();
    step($g);
    echo total($g);
}

function byClosure(): void
{
    $g = gen();
    $f = function () use ($g): void {
        foreach ($g as $v) {
            echo $v;
        }
    };
    $f();
    $f();
}

function byClosureThen(): void
{
    $g = gen();
    $f = function () use ($g): void {
        foreach ($g as $v) {
            echo $v;
        }
    };
    $f();
    foreach ($g as $v) {
        echo $v;
    }
}

function byArrow(): void
{
    $g = gen();
    $f = fn (): int => total($g);
    echo $f();
    echo $f();
}

final class Rows
{
    /** @param \Generator<int, int> $rows */
    public function __construct(private \Generator $rows) {}

    public function show(): void
    {
        foreach ($this->rows as $v) {
            echo $v;
        }
    }

    /** @return \Generator<int, int> */
    public function rows(): \Generator
    {
        return $this->rows;
    }
}

function methodTwice(): void
{
    $rows = new Rows(gen());
    $rows->show();
    $rows->show();
}

function handedOut(): void
{
    $rows = new Rows(gen());
    foreach ($rows->rows() as $v) {
        echo $v;
    }
    foreach ($rows->rows() as $v) {
        echo $v;
    }
}

function givenAway(): void
{
    $g = gen();
    $rows = new Rows($g);
    foreach ($g as $v) {
        echo $v;
    }
    $rows->show();
}

/** @param \Generator<int, int> $g
 *  @return \Generator<int, int> */
function same(\Generator $g): \Generator
{
    return $g;
}

function returned(): void
{
    $g = gen();
    $h = same($g);
    foreach ($g as $v) {
        echo $v;
    }
    foreach ($h as $v) {
        echo $v;
    }
}

/** @return \Generator<int, int> */
function usedOnce(): \Generator
{
    $g = gen();
    foreach ($g as $v) {
        echo $v;
    }
    return $g;
}

function gotUsed(): void
{
    foreach (usedOnce() as $v) {
        echo $v;
    }
}

function inArray(): void
{
    $all = [gen()];
    foreach ($all[0] as $v) {
        echo $v;
    }
    foreach ($all as $g) {
        foreach ($g as $v) {
            echo $v;
        }
    }
}

function mapped(): void
{
    $g = gen();
    array_map(function (int $n) use ($g): void { echo total($g); }, [1, 2]);
}

interface Consumer
{
    /** @param \Generator<int, int> $g */
    public function consume(\Generator $g): void;
}

final class Eager implements Consumer
{
    public function consume(\Generator $g): void
    {
        echo total($g);
    }
}

function byInterface(Consumer $c): void
{
    $g = gen();
    $c->consume($g);
    $c->consume($g);
}

/** @param callable(\Generator<int, int>): void $c */
function byCallable(callable $c): void
{
    $g = gen();
    $c($g);
    foreach ($g as $v) {
        echo $v;
    }
}

function loops(): void
{
    $g = gen();
    foreach ([1, 2] as $_) {
        echo total($g);
    }
}

// silent

function fine(): void
{
    $g = gen();
    echo peek($g);
    echo peek($g);
    echo total($g);
    $g = gen();
    echo total($g);
    echo peek($g);
}

function fineClosure(): void
{
    $f = function (): void {
        $g = gen();
        echo total($g);
    };
    $f();
    $f();
}

/** @param iterable<int, int> $g */
function branches(iterable $g): void
{
    if (!is_array($g)) {
        $g = iterator_to_array($g);
    }
    echo totalOf($g);
    echo totalOf($g);
}

/** @param \Generator<int, int> $g */
function replaces(\Generator $g): int
{
    $g = gen();
    return total($g);
}

function replaced(): void
{
    $g = gen();
    echo replaces($g);
    echo total($g);
}

/** @param iterable<int, int> $g */
function iterableTwice(iterable $g): void
{
    echo totalOf($g);
    echo totalOf($g);
}
