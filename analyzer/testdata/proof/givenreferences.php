<?php

namespace GivenReferences;

function assignedAfterCapture(): int
{
    $c = 1;
    $f = function () use (&$c): void {
        $c = 's';
    };
    $c = 2;
    $f();

    return $c;
}

function keepsShared(mixed &$v): void
{
    static $all = [];
    $all[] = &$v;
    if (count($all) > 1) {
        $all[0] = 'x';
    }
}

function sharedKept(): int
{
    $a = 1;
    $b = 2;
    keepsShared($a);
    $a = 3;
    keepsShared($b);

    return $a;
}

final class Bus
{
    /** @var array<mixed> */
    private array $all = [];

    private mixed $one = null;

    /** @var array<int> */
    public array $numbers = [1];

    /** @var int */
    public $documented = 1;

    public int $typed = 1;

    /** @param array<mixed> $values */
    public function store(array $values): void
    {
        $this->all = $values;
    }

    public function keep(mixed &$v): void
    {
        $this->one = &$v;
    }

    public function fire(): void
    {
        $this->all[0] = 'x';
        $this->one = 'x';
    }

    public function keepsOwnItem(): int
    {
        $this->keep($this->numbers[0]);
        $this->fire();

        return $this->numbers[0];
    }

    public function storesLocal(): int
    {
        $a = 1;
        $b = [&$a];
        $this->all = $b;
        $a = 2;
        $this->fire();

        return $a;
    }

    /** @param \Closure(): void $f */
    public function on(\Closure $f): void
    {
        $this->one = $f;
    }

    public function run(): void
    {
        if ($this->one instanceof \Closure) {
            ($this->one)();
        }
    }

    public function listens(mixed &$v): void
    {
        $this->on(function () use (&$v): void {
            $v = 'x';
        });
    }
}

function arrayStored(Bus $bus): int
{
    $a = 1;
    $bus->store([&$a]);
    $a = 2;
    $bus->fire();

    return $a;
}

function ownItem(): int
{
    return (new Bus())->keepsOwnItem();
}

function storesLocal(): int
{
    return (new Bus())->storesLocal();
}

function documentedProperty(Bus $bus): int
{
    $bus->keep($bus->documented);
    $bus->fire();

    return $bus->documented;
}

function listened(Bus $bus): int
{
    $a = 1;
    $bus->listens($a);
    $a = 2;
    $bus->run();

    return $a;
}

/** @param callable(int): void $f */
function callsTwice(callable $f): int
{
    $a = 1;
    $f($a);
    $a = 2;
    $b = 3;
    $f($b);

    return $a;
}

function throughClosure(): int
{
    $kept = [];

    return callsTwice(function (mixed &$v) use (&$kept): void {
        $kept[] = &$v;
        $kept[0] = 'x';
    });
}

function throughName(): int
{
    return callsTwice('GivenReferences\keepsShared');
}

function throughReference(): int
{
    return callsTwice(keepsShared(...));
}

function boundColumn(\PDO $pdo): int
{
    $n = 0;
    $s = $pdo->query("select 'x' as n");
    if ($s === false) {
        return 0;
    }
    $s->bindColumn('n', $n);
    $n = 1;
    $s->fetch(\PDO::FETCH_BOUND);

    return $n;
}

function boundParameter(\PDO $pdo): int
{
    $s = $pdo->prepare('select ?');
    if ($s === false) {
        return 0;
    }
    $n = 0;
    $s->bindParam(1, $n);
    $n = 1;
    $s->execute();

    return $n;
}

function readsCaptured(): int
{
    $a = 1;
    $f = function () use (&$a): void {
        echo $a;
    };
    $a = 2;
    $f();

    return $a;
}

function writesAlike(): int
{
    $a = 1;
    $f = function () use (&$a): void {
        $a = 5;
    };
    $a = 2;
    $f();

    return $a;
}

function typedProperty(Bus $bus): int
{
    $bus->keep($bus->typed);

    return $bus->typed;
}

function bindsByValue(\PDO $pdo): int
{
    $s = $pdo->prepare('select ?');
    if ($s === false) {
        return 0;
    }
    $n = 1;
    $s->bindValue(1, $n);
    $s->execute();

    return $n;
}

/** @param array<int> $v */
function appends(array &$v): void
{
    $v[] = 1;
}

/** @param array<int> $v */
function onwardAppends(array &$v): void
{
    appends($v);
}

function handedOnOnly(): int
{
    $v = [1];
    onwardAppends($v);
    appends($v);
    $s = 0;
    foreach ($v as $n) {
        $s = max($s, $n);
    }

    return $s;
}

function closureOverLocal(): int
{
    return callsTwice(function (int &$v): void {
        $local = &$v;
        $local = 4;
    });
}
