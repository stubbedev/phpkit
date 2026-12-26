<?php

namespace Acme\Given;

final class Given
{
    private $kept = 1;

    public function one()
    {
        return $this->kept;
    }
}
