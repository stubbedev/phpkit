<?php

namespace CollectedUnderGuard;

use Closure;

class D
{
    protected ?Closure $r = null;

    /** @param list<string> $jobs */
    public function kept(array $jobs): void
    {
        $groups = [];
        foreach ($jobs as $job) {
            if (! $this->r) {
                continue;
            }
            $groups[] = $job;
        }
        foreach ($groups as $g) {
            ($this->r)($g);
        }
    }

    /** @param list<string> $jobs */
    public function clearedAfter(array $jobs): void
    {
        $groups = [];
        foreach ($jobs as $job) {
            if (! $this->r) {
                continue;
            }
            $groups[] = $job;
            $this->r = null;
        }
        foreach ($groups as $g) {
            ($this->r)($g);
        }
    }

    /** @param list<string> $jobs */
    public function clearedElsewhere(array $jobs): void
    {
        $groups = [];
        foreach ($jobs as $job) {
            if ($job === 'x') {
                $this->r = null;
                continue;
            }
            if (! $this->r) {
                continue;
            }
            $groups[] = $job;
        }
        foreach ($groups as $g) {
            ($this->r)($g);
        }
    }

    /** @param list<string> $jobs */
    public function clearedByCall(array $jobs): void
    {
        $groups = [];
        foreach ($jobs as $job) {
            if (! $this->r) {
                $this->clear();
                continue;
            }
            $groups[] = $job;
            $this->clear();
        }
        foreach ($groups as $g) {
            ($this->r)($g);
        }
    }

    /** @param list<string> $jobs */
    public function clearedBetween(array $jobs): void
    {
        $groups = $this->r !== null ? [1] : [];
        $this->r = null;
        foreach ($groups as $g) {
            ($this->r)($g);
        }
    }

    /** @param list<string> $jobs */
    public function emptied(array $jobs): void
    {
        $groups = $this->r !== null ? [1] : [];
        $groups[] = 2;
        foreach ($groups as $g) {
            ($this->r)($g);
        }
    }

    public function clear(): void
    {
        $this->r = null;
    }
}
