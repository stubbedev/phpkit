<?php
namespace HeldReferences;
final class Keeps
{
    /** @var mixed */
    private $r;
    /** @param array<int> $a */
    public function keep(array &$a): void { $this->r = &$a; }
    public function change(): void { $this->r = 'x'; }
}
function byRef(): int { $x = 1; $f = function () use (&$x): void { $x = 'changed'; }; $f(); return $x; }
function kept(): int { $a = [1]; $k = new Keeps(); $k->keep($a); $k->change(); return count($a); }
function inArray(): int { $a = 1; $b = [&$a]; $b[0] = 'x'; return $a; }
function copied(): int { $a = 1; $b = [&$a]; $c = $b; $c[0] = 'x'; return $a; }
function viaObject(): int { $a = 1; $o = new \stdClass(); $o->r = &$a; $o->r = 'x'; return $a; }
function viaObjectPassed(callable $f): int { $a = 1; $o = new \stdClass(); $o->r = &$a; $f($o); return $a; }
function passedArray(callable $f): int { $a = 1; $b = [&$a]; $f($b); return $a; }
function byGlobal(): int { global $g; $a = 1; $g = 1; $GLOBALS['g'] = 'x'; return $g; }
function byParam(callable $f): int { $a = 1; $f($a); return $a; }
// silent
function read(): int { $a = 1; $b = [&$a]; echo count($b); return $a; }
function apart(callable $f): int { $a = 1; $b = [&$a]; $c = [2]; $f($c); return $a; }
function otherGlobal(): int { global $g; $g = 1; $GLOBALS['h'] = 'x'; return $g; }
function sameType(): int { global $g; $g = 1; $GLOBALS['g'] = 2; return $g; }
/** @param array<int> $b */
function writes(array $b): void { $b[0] = 5; }
/** @param array<mixed> $b */
function spoils(array $b): void { $b[0] = 'x'; }
function spoiled(): int { $a = 1; $b = [&$a]; spoils($b); return $a; }
function spoiledByClosure(\Closure $f): int { $a = 1; $b = [&$a]; $f($b); return $a; }

final class Taker
{
    /** @param array<mixed> $b */
    public function __construct(array $b = [])
    {
        $b[0] = 'x';
    }

    /** @param array<mixed> $b */
    public function take(array $b): void
    {
        $b[0] = 'x';
    }

    /** @param array<mixed> $b */
    public static function takeStatically(array $b): void
    {
        $b[0] = 'x';
    }
}

function spoiledByMethod(Taker $taker): int
{
    $a = 1;
    $b = [&$a];
    $taker->take($b);

    return $a;
}

function spoiledStatically(): int
{
    $a = 1;
    $b = [&$a];
    Taker::takeStatically($b);

    return $a;
}

function spoiledByConstructor(): int
{
    $a = 1;
    $b = [&$a];
    new Taker($b);

    return $a;
}

function spoiledThroughACopy(): int
{
    $a = 1;
    $b = [&$a];
    $c = $b;
    spoils($c);

    return $a;
}

function spoiledWithin(): int
{
    $a = 1;
    $b = ['x' => [&$a]];
    spoils($b['x']);

    return $a;
}

function unknownGlobal(string $name): int
{
    global $g;
    $g = 1;
    $GLOBALS[$name] = 'x';

    return $g;
}

function untied(): int
{
    $a = 1;
    $b = [&$a];
    unset($b);
    $b = [1];
    spoils($b);

    return $a;
}

function assignedAfter(): int
{
    $a = 1;
    $b = [&$a];
    spoils($b);
    $a = 2;

    return $a;
}

function sorted(): int
{
    $a = 1;
    $b = [&$a, 2];
    sort($b);

    return $a;
}

function apartFromTheReference(): int
{
    $a = 1;
    $b = [[&$a], [1]];
    spoils($b[1]);

    return $a;
}

function passedByValue(callable $f): int
{
    $rows = [['n' => 1], ['n' => 2]];
    $sum = 0;
    foreach ($rows as &$row) {
        $f($rows[1]['n']);
        $sum += $row['n'];
    }

    return $sum;
}

function passedItself(): int
{
    $a = 1;
    $b = [&$a];
    echo abs($b[0]);
    writesNumber($b[0]);

    return $a;
}

function writesNumber(int $n): void
{
    $n = 5;
    echo $n;
}

final class Lender
{
    /** @var array<int> */
    private array $rows = [];

    /** @return array<int> */
    public function &lend(): array
    {
        return $this->rows;
    }

    /** @return array<array<int>> */
    public function lists(): array
    {
        return [$this->rows];
    }
}

function keepsWhatIsReturned(Keeps $keeps, Lender $lender): void
{
    $keeps->keep($lender->lend());
    $keeps->keep($lender->lists()[0]);
}
