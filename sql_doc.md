# `QuerySeriesDetails`

## CTE: `team_map`

```
| alias | wins |
|-------|------|
| A     | 3    |
| B     | 2    |
```

## Join resolution

```
FROM current_series cs
LEFT JOIN current_match cm1
                 ON cm1.id = 1
       LEFT JOIN team_map t1
                 ON t1.alias = cm1.alias
       LEFT JOIN team_info ti1
                 ON ti1.alias = cm1.alias
```

result ->

```
| source        | value      |
|---------------|------------|
| cm1.alias     | A          |
| t1.wins       | 3          |
| ti1.coach     | John       |
| ti1.full_name | Team Alpha |
```

explain:

- `LEFT JOIN current_match cm1 ON cm1.id = 1`: provide alias as an anchor point to fetch the team_details, and align
  wins based on side
- `LEFT JOIN team_map t1 ON t1.alias = cm1.alias`: align the wins count to the left team, based on the alias
- `LEFT JOIN team_info ti1 ON ti1.alias = cm1.alias`: get the team_info of the alias of the left team

## Final Output

```
| total | team_1_wins | team_2_wins | team_1_coach | team_2_coach | team_1_full | team_2_full |
|-------|-------------|-------------|--------------|--------------|-------------|-------------|
| 5     | 3           | 2           | John         | Mike         | Team Alpha  | Team Beta   |
```