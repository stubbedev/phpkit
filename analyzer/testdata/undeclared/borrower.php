<?php

namespace Undeclared\Shared;

final class Borrower
{
    private $borrowed = 1;

    public function run($closure)
    {
        $closure->call($this, 'x');
        $this->taken(1);
        $borrowed = $this->borrowed;
    }

    private function taken($value)
    {
        $value = $value;
    }
}

function usesBorrower()
{
    (new Borrower())->run((new Lends())->lend());
}

final class Renter
{
    private $owned = 1;
    private $kept = 1;

    public function run($closure, $callable)
    {
        $closure->call($this, 'x');
        $callable('y');
        $this->rent(1);
        $this->keep(1);
        $owned = $this->owned;
        $kept = $this->kept;
    }

    private function keep($value)
    {
        $value = $value;
    }

    private function rent($value)
    {
        $this->kept = $value;
    }
}

function usesRenter()
{
    $renter = new Renter();
    $owner = new Owner();
    $renter->run($owner->own(), $owner->callable($renter));
}
