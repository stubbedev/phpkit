<?php

namespace Illuminate\Foundation;

class Application
{
    public function registerCoreContainerAliases()
    {
        foreach ([
            'config' => [\Illuminate\Config\Repository::class],
            'cache' => [],
        ] as $key => $aliases) {
            foreach ($aliases as $alias) {
                $this->alias($key, $alias);
            }
        }
    }

    protected function bindPathsInContainer()
    {
        $this->instance('path.base', '/');
    }

    public function detectEnvironment()
    {
        return $this['env'] = 'local';
    }
}
