<?php

declare(strict_types=1);

namespace ReleaseOrder;

final class Shared
{
    public static mixed $v = null;
    public static mixed $w = null;
    public static int $n = 0;
    public static int $k = 0;
    /** @var array<int, mixed> */
    public static array $items = [];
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

final class Failure extends \Exception
{
    public function __destruct() { Shared::$n = 9; }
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

function listedStatic(): bool
{
    Shared::$v = new Stamps();
    [Shared::$v] = [0];

    return Shared::$v === 0;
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

function removedStaticItem(): bool
{
    Shared::$items = [new Stamps()];
    unset(Shared::$items[0]);

    return Shared::$items === [];
}

function clear(mixed &$v): void { $v = 0; }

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

function leaves(): int
{
    $s = new Stamps();
    Shared::$n = 0;

    return Shared::$n;
}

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

function twiceBoth(): bool
{
    $a = $b = new Stamps();
    Shared::$n = 0;
    $a = 0;
    $b = 0;

    return Shared::$n === 0;
}

function named(): bool
{
    $s = new Stamps();
    Shared::$n = 0;
    $n = 's';
    $$n = 0;

    return Shared::$n === 0;
}
