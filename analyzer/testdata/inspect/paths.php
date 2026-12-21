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

class PropertyOffsets
{
    public string $key = 'a';

    public PropertyOffsets $inner;

    /** @param array<string, mixed> $map */
    public function assigned(array $map): void
    {
        if (is_array($map[$this->key])) {
            $kept = $map[$this->key];
            $this->key = 'b';
            $lost = $map[$this->key];
        }
        $map[$this->key] = 5;
        $written = $map[$this->key];
    }

    /** @param array<string, mixed> $map */
    public function called(array $map): void
    {
        if (is_array($map[$this->key])) {
            $this->reads();
            $kept = $map[$this->key];
            $this->writes();
            $lost = $map[$this->key];
        }
    }

    /** @param array<string, mixed> $map */
    public function replacedOwner(array $map, PropertyOffsets $other): void
    {
        if (is_array($map[$this->inner->key])) {
            $kept = $map[$this->inner->key];
            $this->inner = $other;
            $lost = $map[$this->inner->key];
        }
        if (is_array($map[$other->key])) {
            $kept = $map[$other->key];
            $other->writes();
            $lost = $map[$other->key];
        }
    }

    public function writes(): void { $this->key = 'c'; }

    public function reads(): int { return 1; }
}
