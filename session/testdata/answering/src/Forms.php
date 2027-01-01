<?php

namespace Answering;

class Round extends Form
{
    private ?string $size = null;

    public function sized(): int
    {
        if ($this->size === null || $this->mark === null) {
            return 0;
        }
        $this->marks();

        return \strlen($this->size) + \strlen($this->mark);
    }

    public function resize(?string $size): void
    {
        $this->size = $size;
        $this->other = $size;
    }
}

class Square extends Form
{
    private ?string $size = null;

    public function sized(): int
    {
        if ($this->size === null || $this->mark === null) {
            return 0;
        }
        $this->marks();

        return \strlen($this->size) + \strlen($this->mark);
    }

    protected function mark(): static
    {
        $this->size = null;

        return $this;
    }
}

class Flat extends Form
{
    private ?string $size = null;

    public function sized(): int
    {
        if ($this->size === null || $this->mark === null) {
            return 0;
        }
        $this->marks();

        return \strlen($this->size) + \strlen($this->mark);
    }

    public function resize(?string $size): void
    {
        $this->size = $size;
    }
}

class Long extends Flat
{
    public function longer(): int
    {
        if ($this->mark === null) {
            return 0;
        }
        $this->marks();

        return \strlen($this->mark) + $this->sized();
    }
}

class Wide extends Flat
{
    public function wider(): int
    {
        if ($this->mark === null) {
            return 0;
        }
        $this->sized();

        return \strlen($this->mark);
    }
}
