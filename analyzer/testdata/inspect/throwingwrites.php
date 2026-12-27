<?php

namespace ThrowingWrites;

final class Throws
{
    private ?int $x = null;

    private function fails(): never
    {
        $this->x = 1;
        throw new \LogicException();
    }

    public function call(): ?int
    {
        $this->x = null;
        try {
            $this->fails();
        } catch (\LogicException) {
            if ($this->x !== null) {
                return $this->x;
            }

            return null;
        }
    }
}

final class ThrowsAtTimes
{
    private ?int $x = null;

    private function fails(): void
    {
        $this->x = 1;
        if (rand(0, 1) < 2) {
            throw new \LogicException();
        }
        $this->x = 2;
    }

    public function call(): ?int
    {
        $this->x = null;
        try {
            $this->fails();
        } catch (\LogicException) {
            if ($this->x !== null) {
                return $this->x;
            }

            return null;
        }

        if ($this->x !== null) {
            return $this->x;
        }

        return null;
    }
}

final class ThrowsThrough
{
    private ?int $x = null;

    private function fails(): never
    {
        $this->x = 1;
        throw new \LogicException();
    }

    private function through(): int
    {
        $this->fails();
    }

    public function call(): ?int
    {
        $this->x = null;
        try {
            return $this->through();
        } catch (\LogicException) {
            if ($this->x !== null) {
                return $this->x;
            }

            return null;
        }
    }
}

final class ThrowsInFinally
{
    private ?int $x = null;

    /** @var list<?int> */
    public array $seen = [];

    private function fails(): never
    {
        $this->x = 1;
        throw new \LogicException();
    }

    private function runs(): void
    {
        $this->x = null;
        try {
            $this->fails();
        } finally {
            $this->seen = [$this->x];
        }
    }

    /** @return list<?int> */
    public function call(): array
    {
        try {
            $this->runs();
        } catch (\LogicException) {
        }

        return $this->seen;
    }
}

final class ThrowsAnother
{
    private ?int $x = null;

    private function fails(): never
    {
        $this->x = 1;
        throw new \LogicException();
    }

    public function call(): ?int
    {
        $other = new self();
        $this->x = null;
        try {
            $other->fails();
        } catch (\LogicException) {
            return $this->x ?? $other->x;
        }
    }
}

final class ThrowsOnAnother
{
    private ?int $x = null;

    private function fails(): never
    {
        $this->x = 1;
        throw new \LogicException();
    }

    public function call(): ?int
    {
        $other = new self();
        $other->x = null;
        try {
            $other->fails();
        } catch (\LogicException) {
            if ($other->x !== null) {
                return $other->x;
            }

            return null;
        }
    }
}
