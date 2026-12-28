<?php

namespace Shape;

class Twofold
{
    const A = 'b';

    public function fold(): string
    {
        return 'b';
    }
}

function folding(Twofold $twofold)
{
    return [$twofold->fold(), Twofold::A];
}
