<?php

namespace Shape;

class Painter
{
    use Paints;

    public function painted(): string
    {
        return $this->paint('red');
    }
}
