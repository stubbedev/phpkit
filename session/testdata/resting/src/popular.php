<?php

namespace Resting;

abstract class Popular
{
    public function label()
    {
        return $this->name();
    }

    abstract protected function name();
}
