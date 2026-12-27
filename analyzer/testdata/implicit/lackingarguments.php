<?php

namespace LackingArguments;

/**
 * @template T
 */
class Bag
{
    /** @param array<T> $items */
    public function __construct(private array $items = [])
    {
    }

    /** @param T $item */
    public function add($item): void
    {
        $this->items[] = $item;
    }
}

/** @param Bag<string> $bag */
function text(Bag $bag): void
{
}

/**
 * @template T
 * @return Bag<T>
 */
function bag(): Bag
{
    return new Bag();
}

trait Bags
{
    /**
     * @template T
     * @return Bag<T>
     */
    public static function bag(): Bag
    {
        return new Bag();
    }

    /**
     * @template T
     * @return Bag<T>
     */
    public static function sack(): Bag
    {
        return new Bag();
    }
}

class Maker
{
    use Bags { sack as wrap; }
}

/** @implements \ArrayAccess<int, mixed> */
class Shelf implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool { return true; }

    /**
     * @template T
     * @return Bag<T>
     */
    public function offsetGet(mixed $offset): Bag { return new Bag(); }

    public function offsetSet(mixed $offset, mixed $value): void {}

    public function offsetUnset(mixed $offset): void {}
}

function made(): void
{
    $bag = new Bag();
    $bag->add(1);
    text($bag);
}

function madeByName(): void
{
    $class = Bag::class;
    $bag = new $class();
    $bag->add(1);
    text($bag);
}

function calledByFunction(): void
{
    $bag = bag();
    $bag->add(1);
    text($bag);
}

function calledAsValue(): void
{
    $make = 'LackingArguments\bag';
    $bag = $make();
    $bag->add(1);
    text($bag);
}

function calledByBuiltin(): void
{
    $bag = call_user_func('LackingArguments\bag');
    $bag->add(1);
    text($bag);
}

function calledByMethod(): void
{
    $bag = Maker::bag();
    $bag->add(1);
    text($bag);
}

function calledUnderAnotherName(): void
{
    $bag = Maker::wrap();
    $bag->add(1);
    text($bag);
}

function calledByVariableName(): void
{
    $name = 'bag';
    $bag = Maker::$name();
    $bag->add(1);
    text($bag);
}

/** @param callable-string $bag */
function calledAsClosure(string $bag): void
{
    $make = \Closure::fromCallable('LackingArguments\bag');
    $bag = $make->__invoke();
    $bag->add(1);
    text($bag);
}

function readByOffset(Shelf $shelf): void
{
    $bag = $shelf[1];
    $bag->add(1);
    text($bag);
}

function givenToAnonymous(): object
{
    return new class($bag = new Bag(), $bag->add(1), text($bag)) {
        public function __construct(mixed ...$held)
        {
        }
    };
}
