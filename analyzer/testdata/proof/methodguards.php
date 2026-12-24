<?php

declare(strict_types=1);

namespace MethodGuards;

class Service
{
}

class Caller
{
    public function __construct(private Service $service, private readonly Service $fixed)
    {
    }

    public function tested(): void
    {
        if (method_exists($this->service, 'prepare')) {
            $this->service->prepare();
        }
        if (method_exists($this->fixed, 'prepare')) {
            $this->fixed->prepare();
        }
    }

    public function testedInAnArgument(Service $service): void
    {
        if (method_exists($service, 'prepare')) {
            $service->prepare(strlen('a'));
        }
    }

    public function untested(): void
    {
        $this->service->prepare();
    }

    public function testedForAnother(): void
    {
        if (method_exists($this->service, 'prepare')) {
            $this->service->finish();
        }
    }
}
