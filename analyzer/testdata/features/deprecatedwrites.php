<?php

namespace Features\DeprecatedWrites;

class Loader
{
    /** @deprecated since 7.2, use $attribute instead */
    protected string $annotation = '';

    /** @deprecated */
    protected static string $default = '';

    protected string $attribute = '';

    public function set(string $class): void
    {
        $this->annotation = $class;
        $this->attribute = $class;
        self::$default = $class;
    }
}
