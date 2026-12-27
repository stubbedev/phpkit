<?php

declare(strict_types=1);

namespace LateArgument;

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
    public function add($item): bool
    {
        $this->items[] = $item;

        return true;
    }
}

/** @param Bag<string> $bag */
function text(Bag $bag): bool
{
    return true;
}

function drawn(): bool
{
    return random_int(0, 1) === 1;
}

/** @throws \RuntimeException */
function failing(): void
{
    if (drawn()) {
        throw new \RuntimeException('failed');
    }
}

function late(?string $name, int $count): void
{
    if ($name === null) {
        return;
    }
    $first = strlen($name) + $count;
    $count = 'three';
    $bag = new Bag();
    $bag->add($first);
    text($bag);
    if ($name === null || $count === 3) {
        echo 'never';
    }
}

function inLoop(int $times): void
{
    $kept = null;
    for ($i = 0; $i < $times; $i++) {
        foreach ([1, 2] as $item) {
            if ($kept === null && $item === 2) {
                $kept = new Bag();
                $kept->add($i);
                continue 2;
            }
        }
        if ($kept !== null) {
            text($kept);
            break;
        }
    }
}

/** @param list<int> $items */
function inClosure(array $items): void
{
    $seen = 0;
    $each = array_map(function (int $item) use (&$seen): bool {
        $seen = 'seen';
        $bag = new Bag();
        $bag->add($item);

        return text($bag);
    }, $items);
    if ($each === [] && $seen === 1) {
        echo 'never';
    }
}

function inArrow(): bool
{
    $held = 1;
    $made = fn(Bag $bag): bool => $bag->add($held) && text($bag);

    return $made(new Bag());
}

function inCatch(): void
{
    $state = 'before';
    try {
        $state = 'within';
        failing();
        $state = 'after';
    } catch (\RuntimeException $e) {
        $bag = new Bag();
        $bag->add($e->getCode());
        text($bag);
        if ($state === 'after') {
            echo 'never';
        }
    } finally {
        $last = new Bag();
        $last->add(1);
        text($last);
    }
}

trait Fills
{
    private int $filled = 0;

    public function fill(): void
    {
        $this->filled = 2;
        if ($this->filled === 2) {
            $bag = new Bag();
            $bag->add($this->filled);
            text($bag);
        }
        if ($this->filled === 3) {
            echo 'never';
        }
    }
}

class Filler
{
    use Fills;
}

class OtherFiller
{
    use Fills;
}

function inTest(?object $given): void
{
    if (isset($given->held) || ($bag = new Bag()) && $bag->add(1) && text($bag)) {
        echo 'tested';
    }
}

function inArgument(): void
{
    $held = [new Bag(), 1];
    if (is_int($held[1]) && ($bag = $held[0]) && $bag->add($held[1]) && text($bag)) {
        echo 'passed';
    }
}

function inMatch(int $count): bool
{
    $limit = 3;

    return match (true) {
        $count > $limit => false,
        ($bag = new Bag()) instanceof Bag && $bag->add($limit) => text($bag),
        default => $limit === 3,
    };
}

function byReference(int &$count): void
{
    $count = 1;
    $bag = new Bag();
    $bag->add($count);
    text($bag);
    $count = 2;
}

/** @return \Generator<int, bool> */
function yielded(): \Generator
{
    yield true;
    $bag = new Bag();
    $bag->add(1);
    yield text($bag);
}

function nested(): object
{
    $outer = new Bag();
    $outer->add(1);
    $made = new class {
        public function make(): void
        {
            $inner = new Bag();
            $inner->add(2);
            text($inner);
        }
    };
    text($outer);

    return $made;
}

/** @param list<int> $items */
function beyondClosure(array $items, bool $either): void
{
    $each = array_map(function (int $item): bool {
        $bag = new Bag();

        return $bag->add($item) && text($bag);
    }, $items);
    $kept = null;
    foreach ($each as $told) {
        try {
            failing();
            $kept = $either ? new Bag() : null;
        } catch (\RuntimeException) {
            $kept = new Bag();
        }
        switch ($told) {
            case true:
                $kept?->add(1);
                break;
            default:
                $kept?->add(2);
        }
    }
    if ($kept !== null) {
        text($kept);
    }
}

function beyondHook(): void
{
    if (!class_exists(Hooked::class, false)) {
        class Hooked
        {
            private int $count = 1;
            public bool $told {
                get => ($bag = new Bag())->add($this->count) && text($bag);
            }
        }
    }
    $after = new Bag();
    if (drawn()) {
        $after->add(1);
    } else {
        $after->add(2);
    }
    text($after);
}

function amongOperands(int $given): void
{
    if (($count = $given + 1) > 2 && ($bag = new Bag()) && $bag->add($count) && strlen((string) $count) > 1) {
        text($bag);
        echo 'counted';
    }
}

function withinIsset(int $given): void
{
    /** @var array<string, array{count: int}> $held */
    $held = drawn() ? ['a' => ['count' => $given]] : [];
    if (isset($held[($bag = new Bag())->add($held['a']['count'] ?? null) ? 'a' : 'b']['count'])) {
        text($bag);
    }
}

$count = 0;
late('a', 1);
inLoop(3);
inClosure([1]);
inArrow();
inCatch();
(new Filler())->fill();
(new OtherFiller())->fill();
inTest(null);
inArgument();
inMatch(1);
byReference($count);
foreach (yielded() as $value) {
    echo $value;
}
nested();
beyondClosure([1], true);
beyondHook();
amongOperands(20);
withinIsset(1);
