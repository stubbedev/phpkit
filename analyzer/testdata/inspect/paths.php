<?php

namespace Paths;

final class FooHandler
{
}

final class Job
{
    public ?object $handler = null;

    private ?FooHandler $own = null;

    public function run(): void
    {
    }

    public function keep(): void
    {
        $this->own = new FooHandler();
        $this->run();
        $this->own = null;
    }
}

function handled(): void
{
    $job = new Job();
    $job->handler = new FooHandler();
    $job->run();
    $job = new Job();
    $job->run();
}
