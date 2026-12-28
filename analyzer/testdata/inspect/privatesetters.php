<?php

namespace Inspect\PrivateSetters;

trait Shaken
{
    public function shakeByTrait(): void
    {
        $this->dropByTrait();
    }

    private function dropByTrait(): void
    {
        $this->low = 'by trait';
    }
}

class Shelf
{
    use Shaken;

    public int|string|null $top = null;

    public int|string|null $low = null;

    public function put(int|string $value): void
    {
        $this->store($value);
    }

    public function putLow(int|string $value): void
    {
        $this->low = $value;
    }

    public function shake(): void
    {
        $this->drop();
    }

    public function putAndShake(int|string $value): void
    {
        $this->low = $value;
        $this->drop();
    }

    public function chained(): static
    {
        return $this->same();
    }

    private function store(int|string $value): void
    {
    }

    private function drop(): void
    {
        $this->low = 'dropped';
    }

    private function same(): static
    {
        return clone $this;
    }
}

final class Box extends Shelf
{
    public function store(int|string $value): void
    {
        $this->top = $value;
    }

    public function drop(): void
    {
    }

    public function dropByTrait(): void
    {
    }

    public function same(): static
    {
        return $this;
    }
}

function usesShelf(): void
{
    $box = new Box();
    $box->put(1);
    $top = $box->top;
    $box->store(2);
    $stored = $box->top;
    $box->putLow(3);
    $low = $box->low;
    $box->shake();
    $shaken = $box->low;
    $other = new Box();
    $other->putAndShake(4);
    $dropped = $other->low;
    $other->chained()->putLow(5);
    $chained = $other->low;
    $box->putLow(6);
    $box->shakeByTrait();
    $traited = $box->low;
}
