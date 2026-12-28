<?php

namespace Declared\Coerced;

final class Meter
{
    private ?string $unit = null;

    public function read(): string
    {
        $this->unit = 'm';

        return $this->shown(5, 1);
    }

    public function unit(): ?string
    {
        return $this->unit;
    }

    private function shown(string $value, float $scale): string
    {
        return $value . $scale . $this->unit;
    }
}
