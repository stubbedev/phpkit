<?php

declare(strict_types=1);

namespace ReleaseOrder;

final class Box
{
    public mixed $v = null;
    public mixed $w = null;

    /** @var array<int, mixed> */
    public array $items = [];
}

final class Shared
{
    public static mixed $v = null;
    public static mixed $w = null;
    public static int $n = 0;
    public static int $k = 0;
    /** @var array<int, mixed> */
    public static array $items = [];
}

final class Writes
{
    public function __construct(private Box $box) {}

    public function __destruct()
    {
        $this->box->v = 'late';
        $this->box->w = 'late';
        $this->box->items = ['late'];
    }

    public function __toString(): string { return 'text'; }
}

final class Stamps
{
    public function __destruct()
    {
        Shared::$v = 'late';
        Shared::$w = 'late';
        Shared::$n = 9;
        Shared::$k = 1;
        Shared::$items = ['late'];
    }

    public function __toString(): string { return 'text'; }
}

final class Refers
{
    public function __construct(public int &$r) {}

    public function __destruct() { $this->r = 7; }
}

final class Failure extends \Exception
{
    public function __destruct() { Shared::$n = 9; }
}

function property(): bool
{
    $b = new Box();
    $b->v = new Writes($b);
    $b->v = 0;

    return $b->v === 0;
}

function other(): bool
{
    $b = new Box();
    $b->w = 0;
    $b->v = new Writes($b);
    $b->v = 0;

    return $b->w === 0;
}

function propertyItem(): bool
{
    $b = new Box();
    $b->items = [new Writes($b)];
    $b->items[0] = 0;

    return $b->items[0] === 0;
}

function propertyNested(): bool
{
    $b = new Box();
    $b->items = [[new Writes($b)]];
    $b->items[0][0] = 0;

    return $b->items === [[0]];
}

function staticProperty(): bool
{
    Shared::$v = new Stamps();
    Shared::$v = 0;

    return Shared::$v === 0;
}

function staticItem(): bool
{
    Shared::$items = [new Stamps()];
    Shared::$items[0] = 0;

    return Shared::$items[0] === 0;
}

function filled(): bool
{
    $b = new Box();
    $b->v = null;
    $b->v ??= 0;

    return $b->v === 0;
}

function listed(): bool
{
    $b = new Box();
    $b->v = new Writes($b);
    [$b->v, $x] = [0, 1];

    return $b->v === 0;
}

function listedStatic(): bool
{
    Shared::$v = new Stamps();
    [Shared::$v] = [0];

    return Shared::$v === 0;
}

function listedKey(): int
{
    $l = [];
    $s = new Stamps();
    Shared::$k = 0;
    [$s, $l[Shared::$k]] = [0, 1];

    return array_key_first($l) === 0 ? 1 : 0;
}

function listedBoth(): bool
{
    $b = new Box();
    $b->v = new Writes($b);
    [$b->v, $b->w] = [0, 1];

    return $b->w === 1;
}

function iterated(): bool
{
    $b = new Box();
    $b->v = new Writes($b);
    $same = false;
    foreach ([0] as $b->v) {
        $same = $b->v === 0;
    }

    return $same;
}

function iteratedStatic(): bool
{
    Shared::$v = new Stamps();
    $same = false;
    foreach ([0] as Shared::$v) {
        $same = Shared::$v === 0;
    }

    return $same;
}

function iteratedKey(): bool
{
    Shared::$v = new Stamps();
    $same = false;
    foreach ([5 => 0] as Shared::$v => $x) {
        $same = Shared::$v === 5;
    }

    return $same;
}

function writtenByOther(): bool
{
    Shared::$v = new Stamps();
    maybeStamps(false);
    Shared::$v = 0;

    return Shared::$v === 0;
}

function maybeStamps(bool $writes): void
{
    if ($writes) {
        Shared::$v = 1;
    }
}

function resetUnknown(): bool
{
    Shared::$v = null;

    return Shared::$v === null;
}

function iteratedVariable(): bool
{
    $x = new Stamps();
    Shared::$n = 0;
    $same = false;
    foreach ([0] as $x) {
        $same = Shared::$n === 0;
    }

    return $same;
}

function caught(): bool
{
    $e = new Failure();
    Shared::$n = 0;
    try {
        throw new \LogicException();
    } catch (\LogicException $e) {
        return Shared::$n === 0;
    }
}

function removed(): bool
{
    $b = new Box();
    $b->v = new Writes($b);
    unset($b->v);

    return isset($b->v);
}

function removedStaticItem(): bool
{
    Shared::$items = [new Stamps()];
    unset(Shared::$items[0]);

    return Shared::$items === [];
}

function clear(mixed &$v): void { $v = 0; }

function given(): bool
{
    $b = new Box();
    $b->w = 0;
    $b->v = new Writes($b);
    clear($b->v);

    return $b->w === 0;
}

function givenStatic(): bool
{
    $s = new Stamps();
    Shared::$n = 0;
    clear($s);

    return Shared::$n === 0;
}

function declaredStatic(): bool
{
    $s = new Stamps();
    Shared::$n = 0;
    static $s = 1;

    return Shared::$n === 0;
}

function declaredGlobal(): bool
{
    $s = new Stamps();
    Shared::$n = 0;
    global $s;

    return Shared::$n === 0;
}

function bound(): bool
{
    $s = new Stamps();
    $y = 1;
    Shared::$n = 0;
    $s = &$y;

    return Shared::$n === 0;
}

function boundProperty(): bool
{
    $b = new Box();
    $b->w = 0;
    $b->v = new Writes($b);
    $y = 1;
    $b->v = &$y;

    return $b->w === 0;
}

function leaves(): int
{
    $s = new Stamps();
    Shared::$n = 0;

    return Shared::$n;
}

function returned(): bool { return leaves() === 0; }

function returnedAfter(): bool
{
    leaves();

    return Shared::$n === 0;
}

function quiet(): void { $s = new Stamps(); }

function afterQuiet(): bool
{
    Shared::$n = 0;
    quiet();

    return Shared::$n === 0;
}

function make(): Stamps { return new Stamps(); }

function discarded(): bool
{
    Shared::$n = 0;
    make();

    return Shared::$n === 0;
}

function discardedNew(): bool
{
    Shared::$n = 0;
    new Stamps();

    return Shared::$n === 0;
}

function discardedNewProperty(): bool
{
    $b = new Box();
    $b->v = 0;
    new Writes($b);

    return $b->v === 0;
}

function twice(): bool
{
    $a = $b = new Stamps();
    Shared::$n = 0;
    $a = 0;

    return Shared::$n === 0;
}

function twiceBoth(): bool
{
    $a = $b = new Stamps();
    Shared::$n = 0;
    $a = 0;
    $b = 0;

    return Shared::$n === 0;
}

function twiceSlots(): bool
{
    $b = new Box();
    $b->v = $b->w = new Writes($b);
    $b->w = 0;
    $b->v = 0;

    return $b->v === 0;
}

function named(): bool
{
    $s = new Stamps();
    Shared::$n = 0;
    $n = 's';
    $$n = 0;

    return Shared::$n === 0;
}

function local(): bool
{
    $x = 1;
    $f = new class($x) {
        public function __construct(public int &$r) {}
        public function __destruct() { $this->r = 7; }
    };
    $x = 2;
    $f = 0;

    return $x === 2;
}

function localNamed(): bool
{
    $x = 1;
    $f = new Refers($x);
    $x = 2;
    $f = 0;

    return $x === 2;
}

function localItself(): bool
{
    $x = 1;
    $f = [new Refers($x)];
    $x = 2;
    unset($f);

    return $x === 2;
}

function condition(): bool
{
    $b = new Box();
    $b->v = new Writes($b);

    return ($b->v = 0) === 0 && $b->v === 0;
}

function conditionBranch(): bool
{
    Shared::$v = new Stamps();
    if ((Shared::$v = 0) === 0) {
        return Shared::$v === 0;
    }

    return true;
}

function conditionTruthy(): bool
{
    Shared::$v = new Stamps();

    return (Shared::$v = 1) ? Shared::$v === 1 : true;
}

function conditionVariable(): bool
{
    $s = new Stamps();
    Shared::$n = 0;

    return ($s = 1) && Shared::$n === 0;
}

function handled(Box $b): bool
{
    $old = $b->v;
    $b->v = 0;

    return $b->v === 0 && $old !== $b;
}

function counted(): bool
{
    $b = new Box();
    $b->v = 1;
    $b->v = 2;

    return $b->v === 2;
}

function unshared(): bool
{
    $s = new Stamps();
    $n = 1;
    $s = 0;

    return $n === 1 && $s === 0;
}

function plainObject(): bool
{
    $b = new Box();
    $b->v = 3;
    $c = new Box();
    $c = null;

    return $b->v === 3 && $c === null;
}

function swapped(): bool
{
    $a = 1;
    $b = 2;
    [$a, $b] = [$b, $a];

    return $a === 2 && $b === 1;
}

function lastItem(): int
{
    $last = 0;
    foreach ([1, 2, 3] as $n) {
        $last = $n;
    }

    return $last;
}

final class Memo
{
    /** @var array<string, mixed> */
    public array $items = [];

    public function filled(string $key): bool
    {
        if (!isset($this->items[$key])) {
            $this->items[$key] = [];

            return $this->items[$key] === [];
        }

        return true;
    }

    public function replaced(string $key): bool
    {
        if (isset($this->items[$key])) {
            $this->items[$key] = 5;

            return $this->items[$key] === 5;
        }

        return true;
    }
}
