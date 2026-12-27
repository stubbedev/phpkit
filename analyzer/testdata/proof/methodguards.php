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

class Remembers
{
    public int $held = 0;

    public function writes(): void
    {
        $wakes = method_exists($this, '__wakeup');
        $this->held = 1;
        if ($wakes) {
            $this->__wakeup();
        }
    }

    public function writesOther(Remembers $other): void
    {
        $wakes = method_exists($this, '__wakeup');
        $other->held = 1;
        if ($wakes) {
            $this->__wakeup();
        }
    }

    /** @param callable(): void $run */
    public function calls(callable $run): void
    {
        $wakes = method_exists($this, '__wakeup');
        $run();
        if ($wakes) {
            $this->__wakeup();
        }
    }
}

final class Wakes extends Remembers
{
    public function __wakeup(): void
    {
        echo 'awake';
    }
}

(new Wakes())->writes();
(new Wakes())->writesOther(new Wakes());
(new Wakes())->calls(static function (): void {});
