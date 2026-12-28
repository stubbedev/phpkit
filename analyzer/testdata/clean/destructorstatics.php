<?php

declare(strict_types=1);

namespace DestructorStatics;

final class Dies
{
    public static int $dead = 0;

    public function __destruct()
    {
        self::$dead++;
    }
}

final class Buried
{
    public static int $dead = 0;

    public ?Buried $other = null;

    public function __destruct()
    {
        $this->bury();
    }

    private function bury(): void
    {
        self::$dead++;
    }
}

final class Holder
{
    public ?Dies $held = null;
}

final class Given
{
    public function __construct(public Dies $held) {}
}

final class Pile
{
    public static ?Pile $shared = null;

    /** @var array<string, Buried> */
    public array $items = [];
}

final class Plain
{
    public static int $made = 0;

    public ?Plain $next = null;
}

final class Counter
{
    public static int $count = 0;

    public static function up(): void
    {
        self::$count++;
    }

    public function reset(): int
    {
        self::$count = 4;

        return 1;
    }
}

function direct(): bool
{
    $d = new Dies();
    Dies::$dead = 0;
    unset($d);

    return Dies::$dead === 0;
}

function nulled(): bool
{
    $d = new Dies();
    Dies::$dead = 0;
    $d = null;

    return Dies::$dead === 0;
}

function replaced(): bool
{
    $d = new Dies();
    Dies::$dead = 0;
    $d = 5;

    return Dies::$dead === 0;
}

function held(): bool
{
    $h = new Holder();
    $h->held = new Dies();
    Dies::$dead = 0;
    unset($h);

    return Dies::$dead === 0;
}

function given(): bool
{
    $h = new Given(new Dies());
    Dies::$dead = 0;
    unset($h);

    return Dies::$dead === 0;
}

function heldNulled(): bool
{
    $h = new Holder();
    $h->held = new Dies();
    Dies::$dead = 0;
    $h->held = null;

    return Dies::$dead === 0;
}

function listed(): bool
{
    $l = [new Dies()];
    Dies::$dead = 0;
    unset($l);

    return Dies::$dead === 0;
}

function item(): bool
{
    $l = [new Dies()];
    Dies::$dead = 0;
    unset($l[0]);

    return Dies::$dead === 0;
}

function param(Holder $h): bool
{
    Dies::$dead = 0;
    unset($h);

    return Dies::$dead === 0;
}

function popped(): bool
{
    $l = [new Buried()];
    Buried::$dead = 0;
    array_pop($l);

    return Buried::$dead === 0;
}

function matched(): bool
{
    $d = new Buried();
    Buried::$dead = 0;
    preg_match('/a/', 'a', $d);

    return Buried::$dead === 0;
}

function shared(): bool
{
    $pile = new Pile();
    $pile->items['a'] = new Buried();
    Pile::$shared = $pile;
    unset($pile);
    Buried::$dead = 0;
    Pile::$shared = null;

    return Buried::$dead === 0;
}

function caught(): bool
{
    $d = new Buried();
    Buried::$dead = 0;
    try {
        throw new \Exception();
    } catch (\Exception $d) {
    }

    return Buried::$dead === 0;
}

function buries(): void
{
    $d = new Buried();
    $pile = new Pile();
    $pile->items['a'] = $d;
}

function called(): bool
{
    Buried::$dead = 0;
    buries();

    return Buried::$dead === 0;
}

function counted(): bool
{
    Counter::$count = 0;
    Counter::up();

    return Counter::$count === 0;
}

function countedOn(Counter $counter): bool
{
    Counter::$count = 0;
    $counter->reset();

    return Counter::$count === 0;
}

function none(): bool
{
    $h = new Holder();
    Dies::$dead = 0;
    unset($h);

    return Dies::$dead === 0;
}

function kept(Dies $d): bool
{
    $e = $d;
    Dies::$dead = 0;
    unset($d);

    return Dies::$dead === 0 && $e instanceof Dies;
}

function plain(Plain $p): bool
{
    Plain::$made = 0;
    $p->next = null;
    $p = null;

    return Plain::$made === 0;
}

function numbers(): bool
{
    Dies::$dead = 0;
    $l = [3, 2, 1];
    sort($l);
    array_pop($l);
    $l = [];

    return Dies::$dead === 0;
}

function sorted(): int
{
    $l = [new Buried(), new Buried()];
    Buried::$dead = 0;
    usort($l, static fn(Buried $a, Buried $b): int => spl_object_id($a) <=> spl_object_id($b));

    return Buried::$dead === 0 ? count($l) : 0;
}

function other(): bool
{
    Counter::$count = 0;
    $d = new Dies();
    unset($d);

    return Counter::$count === 0;
}

function resets(): \Closure
{
    return function (): void {
        $this->reset();
    };
}

function bound(): bool
{
    Counter::$count = 0;
    $reset = resets()->bindTo(new Counter());

    return Counter::$count === 0 && $reset !== null;
}

function cleared(): bool
{
    $gone = new Dies();
    Dies::$dead = 0;
    clears($gone);

    return Dies::$dead === 0;
}

function clears(?Dies &$given): void
{
    $given = null;
}

function clearedByAnother(): bool
{
    $gone = new Dies();
    Dies::$dead = 0;
    handsOn($gone);

    return Dies::$dead === 0;
}

function handsOn(?Dies &$given): void
{
    clears($given);
}

function lent(): bool
{
    $lent = new Dies();
    Dies::$dead = 0;
    keepsGiven($lent);

    return Dies::$dead === 0 && $lent instanceof Dies;
}

function keepsGiven(Dies &$given): bool
{
    return $given instanceof Dies;
}

function heldByClosure(): bool
{
    $gone = new Dies();
    $holds = function () use ($gone): bool {
        return $gone instanceof Dies;
    };
    unset($gone);
    Dies::$dead = 0;
    $holds = null;

    return Dies::$dead === 0 && $holds === null;
}

function heldByArrow(): bool
{
    $gone = new Dies();
    $holds = fn(): bool => $gone instanceof Dies;
    unset($gone);
    Dies::$dead = 0;
    unset($holds);

    return Dies::$dead === 0;
}

function holdsNothing(int $number): bool
{
    $adds = fn(int $to): int => $to + $number;
    Dies::$dead = 0;
    unset($adds);

    return Dies::$dead === 0;
}
