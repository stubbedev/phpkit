<?php

namespace Inspect\CoalescedProperties;

class Listener
{
}

class Tracer
{
    /** @var \SplObjectStorage<Listener, array{string, int}>|null */
    private ?\SplObjectStorage $calls = null;

    private ?\SplObjectStorage $plain = null;

    public function trace(): void
    {
        $this->calls ??= new \SplObjectStorage();
        $calls = $this->calls;
        $this->plain ??= new \SplObjectStorage();
        $plain = $this->plain;
    }
}
