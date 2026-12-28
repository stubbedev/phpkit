<?php

namespace Shape;

final class Tile extends Square
{
    use Colours { paint as protected colour; }

    public function both(): string
    {
        return $this->colour('red') . $this->name . self::LABEL;
    }
}
