<?php

namespace Proof\HeldIndex;

final class Cursor
{
    /** @var int<0, max> */
    private int $at = 0;

    /** @param list<string> $all */
    public function __construct(private array $all)
    {
    }

    public function next(): void
    {
        ++$this->at;
    }

    public function current(): string
    {
        return $this->at < count($this->all) ? $this->all[$this->at] : '';
    }

    public function above(): string
    {
        if ($this->at >= count($this->all)) {
            return '';
        }

        return $this->all[$this->at];
    }

    public function beyond(): string
    {
        return $this->at <= count($this->all) ? $this->all[$this->at] : '';
    }

    public function moved(): string
    {
        if ($this->at < count($this->all)) {
            $this->next();

            return $this->all[$this->at];
        }

        return '';
    }

    public function stepped(): string
    {
        if ($this->at < count($this->all)) {
            $this->at++;

            return $this->all[$this->at];
        }

        return '';
    }

    public function shortened(): string
    {
        if ($this->at < count($this->all)) {
            array_pop($this->all);

            return $this->all[$this->at];
        }

        return '';
    }

    public function anothers(self $other): string
    {
        return $this->at < count($other->all) ? $this->all[$this->at] : '';
    }
}
