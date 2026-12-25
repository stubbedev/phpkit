<?php
namespace WrappedIterators;

/** @implements \Iterator<string, int> */
class Counts implements \Iterator
{
    public function current(): int { return 1; }
    public function key(): string { return 'one'; }
    public function next(): void {}
    public function rewind(): void {}
    public function valid(): bool { return false; }
}

/** @implements \RecursiveIterator<string, \DateTimeInterface> */
class Dates implements \RecursiveIterator
{
    public function current(): \DateTimeInterface { return new \DateTimeImmutable(); }
    public function key(): string { return 'now'; }
    public function next(): void {}
    public function rewind(): void {}
    public function valid(): bool { return false; }
    public function hasChildren(): bool { return false; }
    public function getChildren(): ?\RecursiveIterator { return null; }
}

/**
 * @template T
 */
class Holder
{
    /** @param T $held */
    public function __construct(public $held)
    {
    }
}

/**
 * @template TKey
 * @template TValue
 */
class Limited
{
    /** @param Holder<\Iterator<TKey, TValue>> $source */
    public function __construct(public Holder $source)
    {
    }
}

function walk(Dates $dates, Counts $counts): void
{
    $held = new Holder($counts);
    $limited = new Limited($held);
    $limited;
    $direct = new Limited(new Holder($dates));
    $direct;
    $kept = new Holder($dates);
    $kept;
}
walk(new Dates(), new Counts());
