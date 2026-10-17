<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Tests\Support;

use Illuminate\Database\Eloquent\Model;

/**
 * Host-side model for the `deals` relation. Only used to build the probe
 * query whose WHERE the slot filler extracts — never executed directly.
 */
final class ProbeDealModel extends Model
{
    protected $table = 'deals';

    public $timestamps = false;

    protected $guarded = [];
}
