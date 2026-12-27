<?php

namespace Agreed\ClosedProperty;

final class Output
{
    /** @var closed-resource|resource */
    private $stream;

    /** @var int|resource */
    private $other;

    public function __construct()
    {
        $stream = fopen('php://memory', 'r');
        assert($stream !== false);
        $this->stream = $stream;
        $this->other = $stream;
    }

    public function isOpen(): bool
    {
        return is_resource($this->stream);
    }

    /** @return int|resource */
    public function other()
    {
        return $this->other;
    }
}
