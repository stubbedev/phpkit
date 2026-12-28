<?php

namespace Resting;

abstract class Popular
{
    private $kind = 'popular';

    public function label()
    {
        return $this->name();
    }

    abstract protected function name();
}
