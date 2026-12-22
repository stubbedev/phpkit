<?php

namespace UnresolvedTemplateArguments;

/**
 * @template T
 */
class Box
{
    /**
     * @param T $value
     */
    public function __construct(public $value)
    {
    }

    /**
     * @param T $value
     */
    public function set($value): void
    {
        $this->value = $value;
    }
}

/**
 * @template T
 */
class Bag
{
    /**
     * @param array<T> $items
     */
    public function __construct(private array $items = [])
    {
    }

    /**
     * @param T $item
     */
    public function add($item): void
    {
        $this->items[] = $item;
    }

    /**
     * @return T|null
     */
    public function last()
    {
        foreach ($this->items as $item) {
            return $item;
        }
        return null;
    }
}

/**
 * @template T
 * @param Box<T> $box
 * @param T $value
 * @return T
 */
function put(Box $box, $value)
{
    $box->set($value);
    return $value;
}

/**
 * @template T
 * @param Box<T> $left
 * @param Box<T> $right
 * @return Box<T>
 */
function both(Box $left, Box $right): Box
{
    return rand(0, 1) === 1 ? $left : $right;
}

/** @param Box<int|string> $box */
function wide(Box $box): void
{
    $box->set('a');
}

/** @param Box<string> $box */
function text(Box $box): void
{
    $box->set('a');
}

/** @param Bag<int> $bag */
function ints(Bag $bag): void
{
    $bag->add(1);
}

class Owner
{
    /** @var Box<int|null> */
    private Box $box;

    /** @var Bag<string> */
    private Bag $bag;

    public function __construct()
    {
        $box = new Box(1);
        $this->box = $box;
        $this->bag = new Bag();
        $this->box = new Box('a');
    }

    /** @return Box<int|float> */
    public function box(): Box
    {
        $box = new Box(1);
        $box->set(2);
        return $box;
    }

    /** @return Box<int> */
    public function wrong(): Box
    {
        $box = new Box(1);
        $box->set('a');
        return $box;
    }

    public function last(): ?string
    {
        return $this->bag->last() ?? (string) $this->box->value;
    }
}

function run(): void
{
    $box = new Box(1);
    wide($box);
    text(new Box(1));
    put(new Box(1), 'a');
    both(new Box(1), new Box('a'));
    $first = new Box(1);
    $second = new Box('a');
    wide(both($first, $second));
    text($first);

    $bag = new Bag();
    $bag->add('x');
    ints($bag);
    $empty = new Bag();
    ints($empty);

    $array = new \ArrayObject();
    $array[] = 1;
    $array['x'] = 2;
    $array->append(3);
}

/**
 * @param array<int> $values
 */
function looped(array $values): void
{
    $bag = new Bag();
    foreach ($values as $value) {
        $bag->add($value);
    }
    ints($bag);
    $nested = new Box(new Box(1));
    $callback = function () use ($nested): void {
        $inner = new Box(2);
        wide($inner);
        text($inner);
        wide($nested->value);
    };
    $callback();
}
