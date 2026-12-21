<?php
namespace Illuminate\Contracts\Container;

interface Container
{
    /**
     * @param string $abstract
     * @return mixed
     */
    public function make($abstract, array $parameters = []);
}
