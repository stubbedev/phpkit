<?php

namespace Undeclared\Shared;

final class Owner
{
    private $owned = 1;
    private $kept = 1;

    public function own()
    {
        $owned = $this->owned;
        $kept = $this->kept;
        return function ($value) {
            $this->owned = $value;
            $this->keep('kept');
            return static::class;
        };
    }

    public function callable($renter)
    {
        return [$renter, 'rent'];
    }

    private function keep($value)
    {
        $this->kept = $value;
    }

    private function rent($value)
    {
        return $value;
    }
}
