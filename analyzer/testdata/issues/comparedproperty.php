<?php

namespace ComparedProperty;

class Environments
{
    /** @param array<string> $environments */
    public function matches(array $environments): bool
    {
        return $environments !== [];
    }

    public function concrete(object $instance): ?string
    {
        if ($instance->environments === ['*']) {
            return null;
        }
        if ($this->matches($instance->environments)) {
            return $instance->concrete;
        }
        return null;
    }
}
