<?php

namespace CallablePairs;

function take(callable $c): void
{
}

/** @param callable(int): string $c */
function takeSignature(callable $c): void
{
}

class Named
{
    public function m(): void
    {
    }
}

/** @param object{foo: int} $shape */
function unguarded(object $object, object $shape): void
{
    take([$object, 'm']);
    takeSignature([$object, 'm']);
    array_map([$object, 'm'], [1]);
    [$object, 'm']();
    take([$shape, 'm']);
}

/** @return callable */
function returned(object $object)
{
    return [$object, 'm'];
}

/**
 * @template T of object
 * @param T $object
 */
function bounded(object $object): void
{
    take([$object, 'm']);
}

function guarded(object $object, Named $named): void
{
    if (method_exists($object, 'm')) {
        take([$object, 'm']);
        take([$object, 'n']);
        takeSignature([$object, 'M']);
        take([1 => 'm', 0 => $object]);
        [$object, 'm']();
        $pair = [$object, 'm'];
        $pair();
        $copy = $object;
        take([$copy, 'm']);
        $clone = clone $object;
        take([$clone, 'm']);
        $closure = function () use ($object): void {
            take([$object, 'm']);
        };
        $closure();
        $arrow = fn () => take([$object, 'm']);
        $arrow();
        $object->m();
        written($object);
        $object->m();
        take([$object, 'm']);
        $object = $named;
        take([$object, 'n']);
    }
    if (method_exists($named, 'n')) {
        take([$named, 'n']);
    }
}

function written(object $object): void
{
    $object->foo = 1;
}

function checked(object $object, object $invoked): void
{
    if (method_exists($invoked, '__invoke')) {
        take($invoked);
        take([$invoked, '__invoke']);
    }
    $pair = [$object, 'm'];
    if (is_callable($pair)) {
        take($pair);
        take([$object, 'm']);
    }
    if (!is_callable([$object, 'm'])) {
        return;
    }
    take([$object, 'm']);
}

class Holder
{
    public object $held;

    public function run(): void
    {
        if (method_exists($this->held, 'm')) {
            take([$this->held, 'm']);
            $this->replace();
            take([$this->held, 'm']);
        }
    }

    public function replace(): void
    {
        $this->held = new Named();
    }
}
