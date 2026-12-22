<?php

namespace Aliasedmethods;

trait Described
{
    private int $count = 0;

    public function info(): array
    {
        return [$this->count, $this->missing()];
    }

    public function text(int $n): string
    {
        return $n;
    }

    protected function hidden(): string
    {
        return 1;
    }
}

final class Period
{
    use Described {
        Described::info as base;
        text as protected baseText;
        hidden as private;
    }

    /** @return array{int} */
    public function info(): array
    {
        return [1];
    }

    public function text(int $n): string
    {
        return $this->baseText($n) . count($this->base());
    }

    protected function hidden(): string
    {
        return '';
    }
}

final class Plain
{
    use Described;
}
