<?php

namespace LearnedReferences;

final class Handling
{
    private ?object $handler = null;
    private bool $ran = false;
    private int $count = 0;

    public function configure(bool $kernel): void
    {
        $this->ran = false;
        $hasRun = null;
        if (!$this->handler) {
            if ($kernel) {
                $hasRun = &$this->ran;
                $this->handler = static function () use (&$hasRun): void {
                    $hasRun = true;
                };
            }
        }
        if ($this->handler) {
            $this->handler = null;
        }
    }

    public function counted(bool $kernel): ?int
    {
        $count = null;
        if ($kernel) {
            $count = &$this->count;
        }
        if ($count === null) {
            return null;
        }
        $count++;

        return $count;
    }

    public function cleared(bool $kernel): void
    {
        $count = null;
        if ($kernel) {
            $count = &$this->count;
        }
        if ($count !== null) {
            $count = null;
        }
    }
}
