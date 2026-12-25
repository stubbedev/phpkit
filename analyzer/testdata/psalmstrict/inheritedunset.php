<?php

namespace InheritedUnset;

abstract class Printer
{
    protected \ArrayObject $output;

    private \ArrayObject $hidden;

    public function print(\ArrayObject $output): void
    {
        $this->output = $output;
        $this->hidden = $output;
        $this->printed();
    }

    public function count(): int
    {
        return $this->hidden->count();
    }

    abstract protected function printed(): void;
}

class Counting extends Printer
{
    public function printed(): void
    {
        echo $this->output->count();
    }
}

class Named extends Printer
{
    public function __construct(private readonly string $name)
    {
        $this->output = new \ArrayObject();
    }

    protected function printed(): void
    {
        echo $this->name;
    }
}
