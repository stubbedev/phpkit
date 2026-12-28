<?php

declare(strict_types=1);

namespace OverridableWrites;

class Door
{
    public bool $open = false;
    public int $uses = 0;

    public function touch(): void
    {
        $this->uses = 1;
    }

    final public function count(): void
    {
        $this->uses = 2;
    }

    public function read(): string
    {
        return $this->uses . 'x';
    }

    public function peek(): int
    {
        return 1;
    }

    final public function peekFinal(): int
    {
        return 1;
    }

    public function nested(): void
    {
        $this->touch();
    }

    public function ownPeek(): string
    {
        $this->open = false;
        $this->peek();

        return $this->open ? 'open' : 'closed';
    }

    public function ownPeekFinal(): string
    {
        $this->open = false;
        $this->peekFinal();

        return $this->open ? 'open' : 'closed';
    }

    public function own(): string
    {
        $this->open = false;
        $this->touch();

        return $this->open ? 'open' : 'closed';
    }

    public function ownNested(): string
    {
        $this->open = false;
        $this->nested();

        return $this->open ? 'open' : 'closed';
    }

    public function ownFinal(): string
    {
        $this->open = false;
        $this->count();

        return $this->open ? 'open' : 'closed';
    }

    public function ownRead(): string
    {
        $this->open = false;
        $this->read();

        return $this->open ? 'open' : 'closed';
    }
}

class Opening extends Door
{
    public function touch(): void
    {
        $this->open = true;
    }

    public function read(): string
    {
        $this->open = true;

        return '';
    }
}

class Peeking extends Door
{
    public function peek(): int
    {
        $this->open = true;

        return 2;
    }
}

final class Shut
{
    public bool $open = false;
    public int $uses = 0;

    public function touch(): void
    {
        $this->uses = 1;
    }

    public function own(): string
    {
        $this->open = false;
        $this->touch();

        return $this->open ? 'open' : 'closed';
    }
}

final class Outside
{
    public function passed(Door $door): string
    {
        $door->open = false;
        $door->touch();

        return $door->open ? 'open' : 'closed';
    }

    public function nested(Door $door): string
    {
        $door->open = false;
        $door->nested();

        return $door->open ? 'open' : 'closed';
    }

    public function reading(Door $door): string
    {
        $door->open = false;
        $door->read();

        return $door->open ? 'open' : 'closed';
    }

    public function peeked(Door $door): string
    {
        $door->open = false;
        $door->peek();

        return $door->open ? 'open' : 'closed';
    }

    public function peekedFinal(Door $door): string
    {
        $door->open = false;
        $door->peekFinal();

        return $door->open ? 'open' : 'closed';
    }

    public function tested(Door $door): string
    {
        if ($door->open) {
            return 'open';
        }
        $door->touch();

        return $door->open ? 'open' : 'closed';
    }

    public function created(): string
    {
        $door = new Door();
        $door->open = false;
        $door->touch();

        return $door->open ? 'open' : 'closed';
    }

    public function shut(Shut $door): string
    {
        $door->open = false;
        $door->touch();

        return $door->open ? 'open' : 'closed';
    }

    public function fixed(Door $door): string
    {
        $door->open = false;
        $door->count();

        return $door->open ? 'open' : 'closed';
    }
}
