<?php

namespace Twins;

class First extends Tool
{
    use Serves;

    protected string $label = 'first';

    protected function handle(string $input): string
    {
        return $this->plain($input);
    }
}
