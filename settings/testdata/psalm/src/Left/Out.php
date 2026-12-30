<?php

namespace App;

final class Left
{
    public function run(): int
    {
        $this->missing();
        $this->absent();
        \nowhere();

        return 'text';
    }
}
