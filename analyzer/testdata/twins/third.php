<?php

namespace Twins;

class Third extends Tool
{
    use Serves;

    protected string $label = 'third';

    protected function handle(string $input): string
    {
        return $this->plain($input);
    }
}
