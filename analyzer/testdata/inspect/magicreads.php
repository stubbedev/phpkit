<?php

namespace MagicReads;

final class Counts
{
    private int $reads = 0;

    public function __get(string $name): string
    {
        $this->reads++;

        return $name;
    }

    private function touch(): void
    {
        $this->missing;
    }

    private function touchOther(self $other): void
    {
        $other->missing;
    }

    private function touchByMethod(): void
    {
        $this->reads;
    }

    public function count(): int
    {
        $this->touch();
        $this->touchOther($this);
        $this->touchByMethod();

        return $this->reads;
    }
}

final class OnlyGives
{
    public function __get(string $name): string
    {
        return $name;
    }

    private function touch(): void
    {
        $this->missing;
    }

    public function call(): void
    {
        $this->touch();
    }
}

final class Hooked
{
    private int $reads = 0;

    private string $name {
        get {
            $this->reads++;

            return 'a';
        }
    }

    private function touch(): void
    {
        $this->name;
    }

    public function count(): int
    {
        $this->touch();

        return $this->reads;
    }
}

final class CountsThrough
{
    private ?int $reads = null;

    public function __get(string $name): string
    {
        $this->load();

        return $name;
    }

    private function load(): void
    {
        $this->reads = 1;
    }

    private function touch(): void
    {
        $this->missing;
    }

    public function call(): ?int
    {
        $this->reads = null;
        $this->touch();

        if ($this->reads !== null) {
            return $this->reads;
        }

        return null;
    }

    public function calls(): ?int
    {
        $this->reads = null;
        $this->missing;

        if ($this->reads !== null) {
            return $this->reads;
        }

        return null;
    }
}
