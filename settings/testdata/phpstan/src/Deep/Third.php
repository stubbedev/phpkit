<?php

namespace App;

final class Third
{
    public function run(): int
    {
        $this->missing();
        $this->absent();
        \nowhere();

        return 'text';
    }
}
