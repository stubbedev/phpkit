<?php

namespace Laminas\Mvc\Controller\Plugin;

class Params extends AbstractPlugin
{
    /**
     * @param string|null $param
     * @return ($param is null ? static : mixed)
     */
    public function __invoke($param = null, mixed $default = null)
    {
        return $this;
    }

    public function fromRoute(?string $param = null, mixed $default = null): mixed
    {
        return $default;
    }
}
