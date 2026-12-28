<?php

namespace ReleasedHolders;

function show(bool $same): void
{
    echo $same ? 'same ' : 'other ';
}

final class Writes
{
    public function __construct(private \Closure $write)
    {
    }

    public function __destruct()
    {
        ($this->write)();
    }
}

final class Box
{
    public mixed $held = null;
}

final class Outer
{
    /** @var list<Box> */
    public array $boxes = [];
}

final class Named
{
    public ?Writes $writes = null;
}

enum Suit
{
    case Hearts;
}

final class Plain
{
    public ?\DateTimeImmutable $at = null;
    public ?\DateTimeZone $zone = null;
    public ?Plain $next = null;
    public Suit $suit = Suit::Hearts;
    /** @var array<string, list<int>> */
    public array $numbers = [];
}

function unsetBox(int &$n, Box $box): void
{
    $n = 5;
    unset($box);
    show($n === 5);
}

function replacedOuter(int &$n, Outer $outer): void
{
    $n = 5;
    $outer = null;
    show($n === 5);
}

function namedDestructor(int &$n, Named $named): void
{
    $n = 5;
    $named = null;
    show($n === 5);
}

/** @param \ArrayObject<int, mixed> $items */
function unsetItems(int &$n, \ArrayObject $items): void
{
    $n = 5;
    unset($items);
    show($n === 5);
}

/** @param \SplObjectStorage<Box, mixed> $items */
function unsetStorage(int &$n, \SplObjectStorage $items): void
{
    $n = 5;
    unset($items);
    show($n === 5);
}

function unsetException(int &$n, \Exception $thrown): void
{
    $n = 5;
    unset($thrown);
    show($n === 5);
}

function unsetPlain(int &$n, Plain $plain): void
{
    $n = 5;
    unset($plain);
    show($n === 5);
}

function unsetDate(int &$n, \DateTimeInterface $date): void
{
    $n = 5;
    unset($date);
    show($n === 5);
}

function thrownWith(Writes $writes): \Exception
{
    return new \Exception('thrown');
}

function outerWith(Box $box): Outer
{
    $outer = new Outer();
    $outer->boxes[] = $box;
    return $outer;
}

function namedWith(Writes $writes): Named
{
    $named = new Named();
    $named->writes = $writes;
    return $named;
}

/** @return \SplObjectStorage<Box, mixed> */
function storageWith(Box $box): \SplObjectStorage
{
    /** @var \SplObjectStorage<Box, mixed> $storage */
    $storage = new \SplObjectStorage();
    $storage[$box] = 1;
    return $storage;
}

$n = 5;
$write = function () use (&$n): Writes {
    return new Writes(function () use (&$n): void {
        $n = 0;
    });
};
$box = function () use ($write): Box {
    $box = new Box();
    $box->held = $write();
    return $box;
};
unsetBox($n, $box());
replacedOuter($n, outerWith($box()));
namedDestructor($n, namedWith($write()));
unsetItems($n, new \ArrayObject([$write()]));
unsetStorage($n, storageWith($box()));
unsetException($n, thrownWith($write()));
unsetPlain($n, new Plain());
unsetDate($n, new \DateTime());
