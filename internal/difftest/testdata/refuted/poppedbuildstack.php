<?php

use Illuminate\Container\Container;

final class SelfBuilt
{
    public function newInstance(): stdClass
    {
        return new stdClass();
    }
}

final class StackedContainer extends Container
{
    public function stackAfterBuilding(object $concrete): array
    {
        $this->buildStack = ['outer'];
        $this->buildSelfBuildingInstance($concrete, new ReflectionClass($concrete));

        return $this->buildStack;
    }
}

return (new StackedContainer())->stackAfterBuilding(new SelfBuilt()) === ['outer'];
