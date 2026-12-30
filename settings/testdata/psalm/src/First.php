<?php

namespace App;

final class First
{
    public function run(): int
    {
        $this->missing();
        $this->absent();
        \nowhere();

        return 'text';
    }
}
