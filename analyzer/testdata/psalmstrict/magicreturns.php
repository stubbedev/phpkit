<?php

namespace PsalmStrict\MagicReturns;

class Documented
{
    /**
     * @param string $name
     * @param int $value
     * @return mixed
     */
    public function __set($name, $value)
    {
        echo $name, $value;
    }
}

class Undocumented
{
    /**
     * @param string $name
     * @param int $value
     */
    public function __set($name, $value)
    {
        echo $name, $value;
    }

    /** @return void */
    public function __wakeup()
    {
        echo 'awake';
    }
}
