<?php

namespace StandIns;

trait Behaves
{
    private int $calls = 0;

    public function greets(): string
    {
        $this->absent();

        return strtoupper($this->name());
    }

    public function measures(): int
    {
        if (is_string($this->label)) {
            return strlen($this->label);
        }

        return array_sum($this->label);
    }

    public function describes(): int
    {
        return parent::described();
    }

    public function counts(): int
    {
        $this->calls++;
        $calls = 1;
        if (is_int($calls)) {
            return $calls;
        }

        return $this->missing;
    }

    public function meets(): string
    {
        return $this instanceof Mike ? $this->name() : $this->calls;
    }

    public function calls(): int
    {
        return $this->unheard(1);
    }

    public function limits(): int
    {
        return self::LIMIT . static::class;
    }

    public function extended(): int
    {
        return $this->magicLabel();
    }

    public function copies(): int
    {
        return clone $this;
    }

    public function given(): void
    {
        taken($this);
        takenBack([$this, 'name']);
    }

    public function writes(): int
    {
        $this->label = 'a';
        $this->resets();
        if ($this->label === 'a') {
            return 1;
        }

        return 'none';
    }
}
