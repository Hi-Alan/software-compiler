<?php

declare(strict_types=1);

namespace SoftwareCompiler\SraLaravel\Support;

enum SubjectType: string
{
    case User = 'user';
    case Org = 'org';
}
