<?php

namespace Proof\PlainMethods;

final class Item
{
    public function run(): void
    {
    }
}

final class Box
{
    /** @param list<string> $all */
    public function __construct(private ?Item $item, private array $all)
    {
    }

    public function getItem(): ?Item
    {
        return $this->item;
    }

    public function hasItem(): bool
    {
        return $this->item !== null;
    }

    public function hasNone(): bool
    {
        return !$this->hasItem();
    }

    public function isItem(): bool
    {
        return $this->getItem() instanceof Item;
    }

    /** @return list<string> */
    public function all(): array
    {
        return $this->all;
    }

    public function count(): int
    {
        return \count($this->all);
    }

    /** @phpstan-assert-if-false non-empty-list<string> $this->all() */
    public function isEmpty(): bool
    {
        return $this->count() === 0;
    }

    /** @phpstan-assert-if-true int<1, max> $this->count() */
    public function isFilled(): bool
    {
        return $this->count() > 0;
    }

    /** @phpstan-assert-if-true int<2, max> $this->count() */
    public function isCrowded(): bool
    {
        return $this->count() > 0;
    }

    public function clear(): void
    {
        $this->item = null;
        $this->all = [];
    }

    public function own(): Item
    {
        return $this->hasItem() ? $this->item : new Item();
    }

    public function gotten(): Item
    {
        return $this->item !== null ? $this->getItem() : new Item();
    }
}

class Open
{
    protected ?Item $item = null;

    public function set(Item $item): void
    {
        $this->item = $item;
    }

    public function getItem(): ?Item
    {
        return $this->item;
    }

    public function hasItem(): bool
    {
        return $this->item !== null;
    }
}

class Hidden
{
    private ?Item $item = null;

    final public function set(Item $item): void
    {
        $this->item = $item;
    }

    final public function hasItem(): bool
    {
        return $this->item !== null;
    }
}

final class Shown extends Hidden
{
    public ?Item $item = null;
}

final class Lazy
{
    private ?Item $item = null;

    public function hasItem(): bool
    {
        return $this->item !== null;
    }

    public function __get(string $name): Item
    {
        return $this->item ??= new Item();
    }
}

function tested(Box $box): Item
{
    return $box->hasItem() ? $box->getItem() : new Item();
}

function denied(Box $box): Item
{
    return $box->hasNone() ? new Item() : $box->getItem();
}

function instance(Box $box): Item
{
    if (!$box->isItem()) {
        return new Item();
    }

    return $box->getItem();
}

function first(Box $box): string
{
    return $box->isEmpty() ? '' : $box->all()[0];
}

function firstOfFilled(Box $box): string
{
    return $box->isFilled() ? $box->all()[0] : '';
}

function cleared(Box $box): Item
{
    if ($box->hasItem()) {
        $box->clear();

        return $box->getItem();
    }

    return new Item();
}

function another(Box $box, Box $other): Item
{
    return $box->hasItem() ? $other->getItem() : new Item();
}

function overridable(Open $open): Item
{
    return $open->hasItem() ? $open->getItem() : new Item();
}

function shadowed(Shown $shown): Item
{
    return $shown->hasItem() ? $shown->item : new Item();
}

function lazy(Lazy $lazy): void
{
    if (!$lazy->hasItem()) {
        $lazy->item->run();
    }
}

final class Queue
{
    /** @var list<int> */
    private array $jobs = [];

    public function add(int $job): void
    {
        $this->jobs[] = $job;
    }

    public function count(): int
    {
        return \count($this->jobs);
    }
}

final class Worker
{
    public int $done = 0;

    /** @param list<int> $jobs */
    public function __construct(private Queue $first, private array $jobs)
    {
    }

    /** @return \Generator<int, int> */
    public function run(): \Generator
    {
        while (true) {
            if ($this->first->count() > 0) {
                break;
            }
            foreach ($this->jobs as $job) {
                yield $job;
                $this->finish();
                if ($this->first->count() > 0) {
                    continue 2;
                }
            }
            break;
        }
    }

    private function finish(): void
    {
        ++$this->done;
    }
}
