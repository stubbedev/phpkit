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
