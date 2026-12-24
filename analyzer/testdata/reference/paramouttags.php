<?php

namespace ParamOutTags;

/** @param-out int $missing */
function out(int &$given): void
{
    $given = 1;
}

class K
{
    /**
     * @param int $absent
     * @param-out int $missing
     * @param-out int $given
     */
    public function a(int &$given): void
    {
        $given = 1;
    }
}
