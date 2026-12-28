<?php

namespace Shape;

class DialMeter extends Meter
{
    public function dial(): ?string
    {
        $this->label = 'dial';
        $this->run();
        $label = $this->label;

        return $label;
    }
}
