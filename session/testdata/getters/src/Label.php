<?php

namespace Shop;

final class Label
{
    public ?string $text = null;

    public function width(Counter $counter): int
    {
        if ($this->text === null) {
            return $counter->count();
        }

        return $counter->count() + strlen($this->text);
    }
}
