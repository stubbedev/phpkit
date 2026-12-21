<?php

namespace Callees;

class Base
{
    public function run(): int
    {
        return 1;
    }

    public static function make(): static
    {
        return new static();
    }
}

class Child extends Base
{
    public function __construct()
    {
    }
}

class Other
{
    public function run(): string
    {
        return '';
    }
}

class Magic
{
    public function __call(string $name, array $args): int
    {
        return 0;
    }
}

class Target
{
    public function forward(int $n): int
    {
        return $n;
    }
}

class Facade
{
}

/** @mixin Target */
class Delegating
{
}

/** @implements \ArrayAccess<string, int> */
class Bag implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    public function offsetGet(mixed $offset): int
    {
        return 1;
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

function helper(int $n): int
{
    return $n;
}

function calls(int $n, Child $child, Base|Other $either, Magic $magic, Facade $facade, Delegating $mixed, Bag $bag, ?Base $maybe): void
{
    $child->run();
    $either->run();
    Child::make();
    $magic->anything(1);
    $facade->forward(2);
    $facade->virtual();
    $mixed->forward(3);
    $bag['key'];
    helper(helper(4));
    new Child();
    $first = $child->run(...);
    $maybe?->run();
    $named = 'Callees\helper';
    $named(5);
    $items = [$child];
    foreach ($items as $item) {
        $item->run();
    }
    $current = $child;
    while ($n > 0) {
        $current->run();
        $current = new Other();
        $n--;
    }
}
