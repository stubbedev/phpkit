<?php

namespace HandedReferences;

final class Counter
{
    /** @var int */
    private $count = 1;

    public function &count(): int
    {
        return $this->count;
    }

    public function read(): int
    {
        return $this->count;
    }
}

final class Open
{
    /** @var int */
    public $count = 1;

    public function read(): int
    {
        return $this->count;
    }
}

final class Native
{
    private int $count = 1;

    public function &count(): int
    {
        return $this->count;
    }

    public function read(): int
    {
        return $this->count;
    }
}

final class Keeper
{
    /** @var array<int, mixed> */
    private array $kept = [];

    public function keep(mixed &$value): void
    {
        $this->kept[0] = &$value;
    }

    public function spoil(): void
    {
        $this->kept[0] = 'text';
    }
}

function result(Counter $counter, Keeper $keeper): int
{
    $keeper->keep($counter->count());
    $keeper->spoil();
    return $counter->read();
}

function resultNamed(Counter $counter, Keeper $keeper): int
{
    $count = &$counter->count();
    $keeper->keep($count);
    $keeper->spoil();
    return $counter->read();
}

function resultOpen(Open $counter, Keeper $keeper): int
{
    $keeper->keep($counter->count);
    $keeper->spoil();
    return $counter->read();
}

function resultNative(Native $counter, Keeper $keeper): int
{
    $keeper->keep($counter->count());
    $keeper->spoil();
    return $counter->read();
}

function resultOpenNamed(Open $counter, Keeper $keeper): int
{
    $count = &$counter->count;
    $keeper->keep($count);
    $keeper->spoil();
    return $counter->read();
}

function written(Counter $counter): int
{
    $count = &$counter->count();
    $count = 'text';
    return $counter->read();
}

function writtenOpen(Open $counter): int
{
    $count = &$counter->count;
    $count = 'text';
    return $counter->read();
}

final class Numbers
{
    /** @var array<int, int> */
    private $numbers = [1];

    /** @return array<int, int> */
    public function &all(): array
    {
        return $this->numbers;
    }

    public function &first(): int
    {
        return $this->numbers[0];
    }

    public function read(): int
    {
        return $this->numbers[0] ?? 0;
    }
}

function item(Numbers $numbers, Keeper $keeper): int
{
    $keeper->keep($numbers->first());
    $keeper->spoil();
    return $numbers->read();
}

function itemNamed(Numbers $numbers, Keeper $keeper): int
{
    $all = &$numbers->all();
    $keeper->keep($all[0]);
    $keeper->spoil();
    return $numbers->read();
}

function rebound(Counter $counter, Keeper $keeper): int
{
    $count = &$counter->count();
    unset($count);
    $count = 1;
    $keeper->keep($count);
    return $counter->read();
}

final class Narrowed
{
    /** @var list<int> */
    private array $items = [];

    /** @var positive-int */
    private int $size = 1;

    /** @return list<int> */
    public function &items(): array
    {
        return $this->items;
    }

    /** @return positive-int */
    public function &size(): int
    {
        return $this->size;
    }
}

function itemsReplaced(Narrowed $narrowed): void
{
    $items = &$narrowed->items();
    $items = ['x'];
}

function itemAppended(Narrowed $narrowed): void
{
    $items = &$narrowed->items();
    $items[] = 'x';
}

function sizeNarrowed(Narrowed $narrowed): void
{
    $size = &$narrowed->size();
    $size = 5;
    $size = -1;
}

function sizeRefused(Narrowed $narrowed): void
{
    $size = &$narrowed->size();
    $size = 'x';
}

function nativeWritten(Native $counter): void
{
    $count = &$counter->count();
    $count = -1;
}

final class Shared
{
    /** @var int */
    private static $count = 1;

    public static function &count(): int
    {
        return self::$count;
    }
}

function sharedWritten(Keeper $keeper): void
{
    $count = &Shared::count();
    $count = 'text';
    $keeper->keep(Shared::count());
}

function eitherWritten(Counter|Native $counter): void
{
    $count = &$counter->count();
    $count = 'text';
}

final class Named
{
    /** @var string */
    private $name = '';

    /** @var int|string */
    private $either = 1;

    public function &name(): string
    {
        return $this->name;
    }

    public function &either(): int|string
    {
        return $this->either;
    }

    public function read(): string
    {
        return $this->name;
    }
}

function branchWritten(Counter $counter, Named $named, bool $counts): int
{
    if ($counts) {
        $held = &$counter->count();
    } else {
        $held = &$named->name();
    }
    $held = 'text';
    return $counter->read();
}

function branchShared(Counter $counter, Named $named, bool $counts): void
{
    if ($counts) {
        $held = &$counter->count();
    } else {
        $held = &$named->either();
    }
    $held = 5;
    $held = 'text';
}

final class Handing
{
    /** @var int */
    private $size = 1;

    public function &size(): int
    {
        return $this->size;
    }

    public function &again(): int
    {
        return $this->size();
    }

    public function &own(): int
    {
        $own = 1;
        return $own;
    }

    public function &endless(): int
    {
        return $this->endless();
    }
}

interface Sized
{
    public function &size(): int;
}

class Overridden
{
    /** @var int */
    protected $size = 1;

    public function &size(): int
    {
        return $this->size;
    }
}

final class Overriding extends Overridden implements Sized
{
    /** @var positive-int */
    private $positive = 1;

    public function &size(): int
    {
        return $this->positive;
    }
}

function &counted(): int
{
    static $count = 1;
    return $count;
}

function &sizeOf(Handing $handing): int
{
    return $handing->size();
}

function againWritten(Handing $handing): void
{
    $size = &$handing->again();
    $size = 'text';
}

function ownWritten(Handing $handing): void
{
    $own = &$handing->own();
    $own = 'text';
}

function endlessWritten(Handing $handing): void
{
    $size = &$handing->endless();
    $size = 2;
}

function sizedWritten(Sized $sized): void
{
    $size = &$sized->size();
    $size = -1;
}

function overriddenWritten(Overridden $overridden): void
{
    $size = &$overridden->size();
    $size = -1;
}

function unknownWritten(mixed $sized): void
{
    $size = &$sized->size();
    $size = -1;
}

function countedWritten(): void
{
    $count = &counted();
    $count = 'text';
}

function sizeOfWritten(Handing $handing): void
{
    $size = &sizeOf($handing);
    $size = 'text';
}

function closureWritten(): void
{
    $counts = function &(): int {
        static $count = 1;
        return $count;
    };
    $count = &$counts();
    $count = 'text';
}

function handedOn(Keeper $keeper, Sized $sized, Handing $handing): void
{
    $keeper->keep($sized->size());
    $keeper->keep(sizeOf($handing));
    $keeper->keep(counted());
    $keeper->keep($handing->own());
}
