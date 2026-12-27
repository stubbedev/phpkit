<?php

namespace Inspect\EscapedCaptures;

final class Keeper
{
    /** @var ?callable */
    public $kept = null;

    public function keep(callable $callable): void
    {
        $this->kept = $callable;
    }

    public function call(): mixed
    {
        return $this->kept === null ? null : ($this->kept)();
    }
}

/** @param array<mixed> $to */
function push(callable $callable, array &$to): void
{
    $to[] = $callable;
}

function run(callable $callable): mixed
{
    return $callable();
}

function inArray(int $x): void
{
    $held = [function () use (&$x) {
        $read = $x;
        return $read;
    }];
    $x = 1.5;
    $held[0]();
    $x = 'text';
    $held[0]();
}

function beforeItIsMade(int $x): void
{
    $x = 'text';
    $x = 1;
    $held = [function () use (&$x) {
        $read = $x;
        return $read;
    }];
    $held[0]();
    $x = null;
    $held[0]();
}

function inProperty(int $x, Keeper $keeper): void
{
    $keeper->kept = function () use (&$x) {
        $read = $x;
        return $read;
    };
    $x = 'text';
    $keeper->call();
}

function asArgument(int $x, Keeper $keeper): void
{
    $keeper->keep(function () use (&$x) {
        $read = $x;
        return $read;
    });
    $x = 'text';
    $keeper->call();
}

function onlyCalled(int $x): void
{
    run(function () use (&$x) {
        $read = $x;
        return $read;
    });
    array_map(function (int $n) use (&$x) {
        $read = $x;
        return $read;
    }, [1]);
    $x = 'text';
    echo $x, "\n";
}

function handedOver(int $x): void
{
    $to = [];
    push(function () use (&$x) {
        $read = $x;
        return $read;
    }, $to);
    $x = 'text';
    foreach ($to as $callable) {
        if (is_callable($callable)) {
            $callable();
        }
    }
}

function copied(int $x): void
{
    $closure = function () use (&$x) {
        $read = $x;
        return $read;
    };
    $copy = $closure;
    $x = 'text';
    $copy();
}

function heldAndCalled(int $x): void
{
    $closure = function () use (&$x) {
        $read = $x;
        return $read;
    };
    $closure();
    $x = 'text';
    $x = 1.5;
    $closure();
}

function inLoop(int $x, Keeper $keeper): void
{
    foreach ([1, 2] as $n) {
        $keeper->call();
        $x = 1;
        $keeper->keep(function () use (&$x) {
            $read = $x;
            return $read;
        });
        $x = 'text';
    }
}

/** @return \Generator<int, int> */
function generated(int $x): \Generator
{
    $make = function () use (&$x) {
        $read = $x;
        yield 1;
        $later = $x;
        echo gettype($read), gettype($later), "\n";
    };
    foreach ($make() as $n) {
        $x = 'text';
        yield $n;
    }
}

/** @return \Closure(): mixed */
function returned(int &$x): \Closure
{
    return function () use (&$x) {
        $read = $x;
        return $read;
    };
}

function unlisted(int $x, string $name): void
{
    $held = [function () use (&$x) {
        $read = $x;
        return $read;
    }];
    $$name = 'text';
    $held[0]();
}

function lent(int $x): void
{
    $other = &$x;
    $held = [function () use (&$x) {
        $read = $x;
        return $read;
    }];
    $other = 'text';
    $held[0]();
    $other = 1;
}

function byTheOther(int $x): void
{
    $read = function () use (&$x) {
        $read = $x;
        return $read;
    };
    $all = [$read, function () use (&$x) {
        $x = 'text';
    }];
    $all[1]();
    $all[0]();
}

function writesInArray(int $x): void
{
    $held = [function () use (&$x) {
        $x = 'text';
    }];
    $held[0]();
    $after = $x;
    echo $after, "\n";
}

function writesInProperty(int $x, Keeper $keeper): void
{
    $keeper->kept = function () use (&$x) {
        $x = 'text';
    };
    $keeper->call();
    $after = $x;
    echo $after, "\n";
}

function writesOnceMore(?int $x): void
{
    $held = [function () use (&$x) {
        $x = null;
    }];
    $x = 1;
    $before = $x;
    $held[0]();
    $after = $x;
    echo gettype($before), gettype($after), "\n";
}

function writesWithin(int $x): void
{
    $outer = function () use (&$x) {
        return function () use (&$x) {
            $x = 'text';
        };
    };
    $outer()();
    $after = $x;
    echo $after, "\n";
}

inArray(1);
beforeItIsMade(1);
inProperty(1, new Keeper());
asArgument(1, new Keeper());
onlyCalled(1);
handedOver(1);
copied(1);
heldAndCalled(1);
inLoop(1, new Keeper());
foreach (generated(1) as $given) {
    echo $given, "\n";
}
$passed = 1;
$returned = returned($passed);
$passed = 'text';
echo gettype($returned()), "\n";
unlisted(1, 'x');
lent(1);
byTheOther(1);
writesInArray(1);
writesInProperty(1, new Keeper());
writesOnceMore(1);
writesWithin(1);
