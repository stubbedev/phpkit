<?php

namespace PsalmStrict\ForgottenGetters;

class Style
{
    public function format(): string
    {
        return '';
    }
}

class Cell
{
    public function __construct(private ?Style $style, private readonly ?string $name)
    {
    }

    public function style(): ?Style
    {
        return $this->style;
    }

    final public function fixed(): ?Style
    {
        return $this->style;
    }

    /** @psalm-mutation-free */
    public function name(): ?string
    {
        return $this->name;
    }

    private function hidden(): ?Style
    {
        return $this->style;
    }

    public function own(): string
    {
        return $this->hidden() !== null ? $this->hidden()->format() : '';
    }
}

final class Sealed
{
    public function __construct(private ?Style $style)
    {
    }

    public function style(): ?Style
    {
        return $this->style;
    }
}

function overridable(Cell $cell): string
{
    if ($cell->style() !== null) {
        return $cell->style()->format();
    }

    return '';
}

function coalesced(Cell $cell): string
{
    return $cell->style()?->format() ?? '';
}

function finals(Cell $cell): string
{
    return $cell->fixed() !== null ? $cell->fixed()->format() : '';
}

function declared(Cell $cell): int
{
    return $cell->name() !== null ? strlen($cell->name()) : 0;
}

function sealed(Sealed $cell): string
{
    return $cell->style() !== null ? $cell->style()->format() : '';
}
