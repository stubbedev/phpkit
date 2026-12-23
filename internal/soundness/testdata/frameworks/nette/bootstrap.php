<?php

const CONFIG = __DIR__ . '/config';

function container(): Nette\DI\Container
{
    static $container;
    if ($container === null) {
        eval((new Nette\DI\Compiler())->setClassName('AppContainer')->loadConfig(CONFIG . '/common.neon')->compile());
        $container = new AppContainer();
    }

    return $container;
}
