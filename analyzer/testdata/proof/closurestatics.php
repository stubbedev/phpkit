<?php

declare(strict_types=1);

namespace ClosureStatics;

use Closure;
use Generator;

final class Dies
{
    public static int $dead = 0;

    public function __destruct()
    {
        self::$dead++;
    }
}

final class Plain
{
    public static int $n = 0;

    public static int $other = 0;

    public static function up(): void
    {
        self::$n++;
    }

    public function raise(): void
    {
        self::$n++;
    }

    public function idle(): int
    {
        return 1;
    }

    public static function maker(): Closure
    {
        return static function (): void {
            self::$n++;
        };
    }

    public function runs(callable $given): void
    {
        $given();
    }

    /** @return Generator<int, int> */
    public static function each(): Generator
    {
        yield 1;
        self::$n++;
        yield 2;
    }

    /** @return Generator<int, int> */
    public static function quietly(): Generator
    {
        yield 1;
        self::$other++;
    }
}

final class Holder
{
    /** @var Closure(): void */
    public Closure $does;

    public int $own = 0;

    public function __construct()
    {
        $this->does = static function (): void {
            Plain::$n++;
        };
    }

    public function does(): bool
    {
        Plain::$n = 0;
        ($this->does)();

        return Plain::$n === 0;
    }

    public function own(): bool
    {
        $f = function (): void {
            $this->own++;
        };
        $this->own = 0;
        $f();

        return $this->own === 0;
    }

    public function ownMapped(): bool
    {
        $this->own = 0;
        array_map(function (int $i): int {
            $this->own += $i;

            return $i;
        }, [1]);

        return $this->own === 0;
    }
}

function local(): void
{
    $d = new Dies();
}

function runs(callable $given): void
{
    $given();
}

function writes(): bool
{
    $f = function (): void {
        Plain::$n++;
    };
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function calls(): bool
{
    $f = function (): void {
        Plain::up();
    };
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function arrow(): bool
{
    $f = fn () => Plain::up();
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function atOnce(): bool
{
    Plain::$n = 0;
    (function (): void {
        Plain::up();
    })();

    return Plain::$n === 0;
}

function closureCalls(): bool
{
    $f = function (): void {
        local();
    };
    Dies::$dead = 0;
    $f();

    return Dies::$dead === 0;
}

function closureLocal(): bool
{
    $f = function (): void {
        $d = new Dies();
    };
    Dies::$dead = 0;
    $f();

    return Dies::$dead === 0;
}

function closureUnset(): bool
{
    $f = function (): void {
        $d = new Dies();
        unset($d);
    };
    Dies::$dead = 0;
    $f();

    return Dies::$dead === 0;
}

function closureDrops(): bool
{
    $f = function (): void {
        new Dies();
    };
    Dies::$dead = 0;
    $f();

    return Dies::$dead === 0;
}

function mapped(): bool
{
    Dies::$dead = 0;
    array_map(function (int $i): int {
        $d = new Dies();

        return $i;
    }, [1]);

    return Dies::$dead === 0;
}

function captured(): bool
{
    $d = new Dies();
    $f = function () use ($d): void {};
    unset($d);
    Dies::$dead = 0;
    $f = null;

    return Dies::$dead === 0;
}

function inItem(): bool
{
    $all = [static function (): void {
        Plain::$n++;
    }];
    Plain::$n = 0;
    $all[0]();

    return Plain::$n === 0;
}

function eachItem(): bool
{
    $all = [static function (): void {
        Plain::$n++;
    }, static function (): void {}];
    Plain::$n = 0;
    foreach ($all as $f) {
        $f();
    }

    return Plain::$n === 0;
}

function returned(): bool
{
    $f = Plain::maker();
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function returnedAtOnce(): bool
{
    Plain::$n = 0;
    Plain::maker()();

    return Plain::$n === 0;
}

function firstClass(): bool
{
    $f = local(...);
    Dies::$dead = 0;
    $f();

    return Dies::$dead === 0;
}

function firstClassStatic(): bool
{
    $f = Plain::up(...);
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function firstClassMethod(): bool
{
    $f = (new Plain())->raise(...);
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function byName(): bool
{
    $f = 'ClosureStatics\local';
    Dies::$dead = 0;
    $f();

    return Dies::$dead === 0;
}

function byArray(): bool
{
    $f = [new Plain(), 'raise'];
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function byArrayGiven(): bool
{
    Plain::$n = 0;
    call_user_func([new Plain(), 'raise']);

    return Plain::$n === 0;
}

function byNameGiven(): bool
{
    Plain::$n = 0;
    call_user_func('ClosureStatics\Plain::up');

    return Plain::$n === 0;
}

function invoked(): bool
{
    $f = static function (): void {
        Plain::$n++;
    };
    Plain::$n = 0;
    $f->__invoke();

    return Plain::$n === 0;
}

function givenToFunction(): bool
{
    Plain::$n = 0;
    runs(static function (): void {
        Plain::$n++;
    });

    return Plain::$n === 0;
}

function givenToMethod(): bool
{
    Plain::$n = 0;
    (new Plain())->runs(static function (): void {
        Plain::$n++;
    });

    return Plain::$n === 0;
}

function onParameter(): bool
{
    $f = static fn (Plain $on) => $on->raise();
    Plain::$n = 0;
    $f(new Plain());

    return Plain::$n === 0;
}

function onCaptured(): bool
{
    $on = new Plain();
    $f = static function () use ($on): void {
        $on->raise();
    };
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function onOwn(): bool
{
    $f = static function (): void {
        $on = new Plain();
        $on->raise();
    };
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function nested(): bool
{
    $inner = static function (): void {
        Plain::$n++;
    };
    $f = static function () use ($inner): void {
        $inner();
    };
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function eitherOf(bool $first): bool
{
    $f = $first ? static function (): void {
        Plain::$n++;
    } : static function (): void {};
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function unknown(callable $f): bool
{
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function callsHolder(): bool
{
    return (new Holder())->does();
}

function ownWritten(): bool
{
    return (new Holder())->own();
}

function ownMapped(): bool
{
    return (new Holder())->ownMapped();
}

function throughHolder(): bool
{
    $holder = new Holder();
    Plain::$n = 0;
    ($holder->does)();

    return Plain::$n === 0;
}

function iterated(): bool
{
    $each = Plain::each();
    Plain::$n = 0;
    foreach ($each as $one) {
    }

    return Plain::$n === 0;
}

function iteratedWithin(): bool
{
    $each = Plain::each();
    Plain::$n = 0;
    $seen = false;
    foreach ($each as $one) {
        $seen = Plain::$n === 0;
    }

    return $seen;
}

function iteratedAtOnce(): bool
{
    Plain::$n = 0;
    foreach (Plain::each() as $one) {
    }

    return Plain::$n === 0;
}

function advanced(): bool
{
    $each = Plain::each();
    $each->current();
    Plain::$n = 0;
    $each->next();

    return Plain::$n === 0;
}

function collected(): bool
{
    $each = Plain::each();
    Plain::$n = 0;
    iterator_to_array($each);

    return Plain::$n === 0;
}

function spread(): bool
{
    $each = Plain::each();
    Plain::$n = 0;
    $all = [...$each];

    return Plain::$n === 0;
}

/** @return Generator<int, bool> */
function delegating(): Generator
{
    $each = Plain::each();
    Plain::$n = 0;
    foreach ($each as $one) {
        yield Plain::$n === 0;
    }
    yield Plain::$n === 0;
}

function delegated(): bool
{
    $last = true;
    foreach (delegating() as $one) {
        $last = $one;
    }

    return $last;
}

/** @return Generator<int, bool> */
function handing(): Generator
{
    Plain::$n = 0;
    yield true;
    yield Plain::$n === 0;
}

function handed(): bool
{
    $last = true;
    foreach (handing() as $one) {
        $last = $one;
        Plain::$n++;
    }

    return $last;
}

function globalWritten(): bool
{
    global $count;
    $f = static function (): void {
        global $count;
        $count++;
    };
    $count = 0;
    $f();

    return $count === 0;
}

function propertyWritten(): bool
{
    $holder = new Holder();
    $f = static function () use ($holder): void {
        $holder->own++;
    };
    $holder->own = 0;
    $f();

    return $holder->own === 0;
}

function keepsNothingWritten(): bool
{
    $f = static function (int $i): int {
        return $i + 1;
    };
    Plain::$n = 0;
    $f(1);

    return Plain::$n === 0;
}

function keepsOther(): bool
{
    $f = static function (): void {
        Plain::$other++;
    };
    Plain::$n = 0;
    $f();

    return Plain::$n === 0;
}

function keepsMapped(): bool
{
    Plain::$n = 0;
    array_map(static fn (int $i): int => $i + 1, [1]);

    return Plain::$n === 0;
}

function keepsOneOfTwo(): bool
{
    $writes = static function (): void {
        Plain::$n++;
    };
    $keeps = static function (): void {};
    $writes();
    Plain::$n = 0;
    $keeps();

    return Plain::$n === 0;
}

function keepsUncalled(): bool
{
    $f = static function (): void {
        Plain::$n++;
    };
    Plain::$n = 0;

    return Plain::$n === 0;
}

function keepsOnParameter(): bool
{
    Plain::$n = 0;
    array_map(static fn (Plain $on): int => $on->idle(), [new Plain()]);

    return Plain::$n === 0;
}

function keepsFirstClass(): bool
{
    $f = strlen(...);
    Plain::$n = 0;
    $f('a');

    return Plain::$n === 0;
}

function keepsIterated(): bool
{
    $each = Plain::quietly();
    Plain::$n = 0;
    foreach ($each as $one) {
    }

    return Plain::$n === 0;
}
