<?php

class Keeps
{
    private $kept;

    public function keep()
    {
        return function () {
            $this->kept = 1;
        };
    }
}
