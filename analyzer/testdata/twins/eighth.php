<?php

namespace Twins;

class Eighth extends Tool
{
    use Serves;

    protected string $label = 'eighth';

    protected function handle(string $input): string
    {
        return $this->plain($input) . $this->label();
    }
}
