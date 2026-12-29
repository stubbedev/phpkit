<?php

class Every extends Above
{
    public $kept;
    public $list = [];

    public function run($given, $other)
    {
        $this->kept = $given;
        $this->list[] = $other;
        $this->pass($other);
        parent::run($given, $other);
        sort($this->list);
        $change = function () {
            $this->kept = null;
            $this->again();
        };
        return $this->chain();
    }
}
