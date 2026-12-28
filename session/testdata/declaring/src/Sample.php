<?php

namespace Shape;

class Sample
{
    private $figure;

    private $seen;

    public function __construct()
    {
        $this->figure = make('square');
    }

    public function area()
    {
        $this->seen = $this->figure->area();
        $this->figure->draw('d');

        return $this->seen;
    }

    public function held()
    {
        return $this->figure->held();
    }

    public function plain()
    {
        $values = [3, 1];
        $album = new Album();
        $album->sorted($values);

        return $values;
    }
}
