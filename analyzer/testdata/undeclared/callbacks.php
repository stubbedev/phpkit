<?php

namespace Undeclared\Callbacks;

final class Scope
{
    private $running = false;

    public function run($operation)
    {
        $this->running = true;
        try {
            return $operation();
        } finally {
            $this->running = false;
        }
    }
}

function ran($callback)
{
    return $callback(1);
}

function gathered($callback)
{
    $made = [];
    $made[] = $callback();

    return $made;
}

function through($callback)
{
    return ran($callback);
}

function either($callback = null)
{
    return is_callable($callback) ? $callback() : $callback;
}

function replaced($callback)
{
    $callback = fn () => 2.5;

    return $callback();
}

function referred($callback)
{
    $other = &$callback;
    $other = fn () => 2.5;

    return $callback();
}

function exchanged($callback)
{
    exchange($callback);

    return $callback();
}

function exchange(&$callback): void
{
    $callback = fn () => 2.5;
}

function unpacked($callback, $other = null)
{
    return $callback();
}

function calledBack(?int $some = null)
{
    $int = ran(fn () => 1);
    $given = ran(fn ($x) => $x);
    $declared = ran(static function () use ($some): ?int { return $some; });
    $named = ran('sqrt');
    $items = gathered(fn () => 1.5);
    $passedOn = through(fn () => [1, 'a']);
    $chosen = either(fn () => 1);
    $left = either();
    $nothing = (new Scope())->run(function () { });
    $scoped = (new Scope())->run(fn () => new Scope());
    $yields = ran(function () { yield 1; });
    $replaced = replaced(fn () => 1);
    $referred = referred(fn () => 1);
    $exchanged = exchanged(fn () => 1);
    $unpacked = unpacked(...[fn () => 1, 'a']);
    $counts = 0;
    $counted = ran(function () use (&$counts) { return ++$counts; });
}

function takesInt(?int $some): int
{
    return ran(static function () use ($some): ?int { return $some; });
}
