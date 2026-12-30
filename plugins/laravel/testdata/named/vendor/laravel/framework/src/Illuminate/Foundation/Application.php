<?php

namespace Illuminate\Foundation;

class Application
{
    public function registerCoreContainerAliases()
    {
        foreach ([
            'config' => [\Illuminate\Config\Repository::class],
        ] as $key => $aliases) {
            foreach ($aliases as $alias) {
                $this->alias($key, $alias);
            }
        }
    }
}
