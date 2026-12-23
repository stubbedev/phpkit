<?php

namespace Twins;

class Sixth extends Tool
{
    use Serves;

    protected string $label = 'sixth';

    protected function handle(string $input): string
    {
        return $this->plain($input) . $this->label();
    }
}
