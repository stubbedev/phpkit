<?php

class Keeps
{
    public function keep()
    {
        return function () {
            $this->kept = 1;
        };
    }
}
