<?php

namespace Twins;

class Second extends Tool
{
    use Serves;

    protected string $label = 'second';

    protected function handle(string $input): string
    {
        return $this->plain($input) . $this->label();
    }
}
