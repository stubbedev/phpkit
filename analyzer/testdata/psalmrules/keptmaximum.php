<?php

namespace Kept;

final class Bar
{
    private int $step = 0;
    private ?int $max = null;

    public function finish(): int
    {
        if (null === $this->max) {
            $this->max = $this->step;
        }

        return $this->max ?? $this->step;
    }

    public function finishAfterRedraw(): int
    {
        if (null === $this->max) {
            $this->max = $this->step;
        }
        $this->redraw();

        return $this->max ?? $this->step;
    }

    public function reset(): bool
    {
        $this->max = null;

        return isset($this->max);
    }

    public function redraw(): void
    {
        $this->max = $this->step > 5 ? null : $this->step;
    }
}
