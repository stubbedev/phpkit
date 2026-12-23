<?php

namespace Twins;

class Fourth extends Tool
{
    use Serves;

    protected string $label = 'fourth';

    protected function handle(string $input): string
    {
        return $this->plain($input) . $this->label();
    }
}
