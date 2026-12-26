<?php

namespace Undeclared\KeptInItself;

final class Nested
{
    private $list = [];
    private $rows = [];

    public function first()
    {
        $this->list[] = $this->list;
        $this->rows[] = ['first' => $this->rows];
    }

    public function second()
    {
        $this->list[] = $this->list;
        $this->rows[] = ['second' => $this->rows];
    }

    public function third()
    {
        $this->list[] = $this->list;
        $this->rows[] = ['third' => $this->rows];
    }

    public function fourth()
    {
        $this->list[] = $this->list;
        $this->rows[] = ['fourth' => $this->rows];
    }

    public function read()
    {
        $list = $this->list;
        $rows = $this->rows;
    }
}

function usesNested()
{
    $nested = new Nested();
    $nested->read();
    $nested->first();
    $nested->second();
    $nested->third();
    $nested->fourth();
    $nested->first();
    $nested->read();
}
