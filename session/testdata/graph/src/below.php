<?php

namespace Graph;

interface Disk
{
}

final class RemoteDisk implements Disk
{
    public function upload(): void
    {
    }
}

function uploads(Disk $disk): void
{
    $disk->upload();
}
