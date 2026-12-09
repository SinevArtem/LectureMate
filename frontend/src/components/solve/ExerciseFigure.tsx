import type { TaskFigure } from '../../data/tasks'

const svgClass = 'block w-full max-w-[340px] rounded-lg border border-border bg-bg text-text'
const label = (n: number) => String(n / 4).replace('-', '−').replace('.', ',')

export function ExerciseFigure({ figure }: { figure: TaskFigure }) {
  if (figure.kind === 'axis') {
    const min = figure.ticks[0]
    const max = figure.ticks[figure.ticks.length - 1]
    const x = (n: number) => 28 + (n - min) * 260 / (max - min)
    const description = figure.points.map(({ label: name, at }) => {
      const lower = figure.ticks.findLast((tick) => tick < at)
      const upper = figure.ticks.find((tick) => tick > at)
      return name + ' между ' + (lower === undefined ? 'первой отметкой' : label(lower)) + ' и ' +
        (upper === undefined ? 'последней отметкой' : label(upper))
    }).join(', ')
    return (
      <svg viewBox="0 0 320 80" className={svgClass} role="img" aria-label={'Координатная прямая. ' + description}>
        <path d="M12 43 H305 m-7 -5 7 5 -7 5" fill="none" stroke="currentColor" />
        {figure.ticks.map((tick) => (
          <g key={tick}>
            <path d={`M${x(tick)} 38 v10`} stroke="currentColor" />
            <text x={x(tick)} y={67} textAnchor="middle" fill="currentColor" fontSize="13">{label(tick)}</text>
          </g>
        ))}
        {figure.points.map((point) => (
          <g key={point.label} className="fill-accent">
            <circle cx={x(point.at)} cy={43} r={4} />
            <text x={x(point.at)} y={29} textAnchor="middle" fontSize="15">{point.label}</text>
          </g>
        ))}
      </svg>
    )
  }

  if (figure.kind === 'graphs') {
    const panelWidth = 118
    const panelHeight = 126
    const unit = 11
    const width = figure.graphs.length * panelWidth
    const panel = (graph: (typeof figure.graphs)[number], index: number) => {
      const left = index * panelWidth
      const mapX = (value: number) => left + 15 + (value + 4) * unit
      const mapY = (value: number) => 110 - (value + 4) * unit
      let path = ''
      let visible = false
      for (const point of graph.points) {
        const inside = point.x >= -4 && point.x <= 4 && point.y >= -4 && point.y <= 4
        if (!inside) {
          visible = false
          continue
        }
        path += visible ? ` L${mapX(point.x).toFixed(1)} ${mapY(point.y).toFixed(1)}` : `M${mapX(point.x).toFixed(1)} ${mapY(point.y).toFixed(1)}`
        visible = true
      }
      return (
        <g key={graph.label}>
          <rect x={left + 1} y={1} width={panelWidth - 2} height={panelHeight - 2} rx="7" fill="none" stroke="currentColor" opacity=".2" />
          {[-3, -2, -1, 1, 2, 3].map((tick) => (
            <g key={tick} stroke="currentColor" opacity=".09">
              <path d={`M${mapX(tick)} 22 V110`} />
              <path d={`M${left + 15} ${mapY(tick)} H${left + 103}`} />
            </g>
          ))}
          <path d={`M${left + 15} ${mapY(0)} H${left + 103} M${mapX(0)} 22 V110`} stroke="currentColor" opacity=".35" />
          <path d={path} fill="none" className="stroke-accent" strokeWidth="2" />
          <text x={left + panelWidth / 2} y={15} textAnchor="middle" fill="currentColor" fontSize="14" fontWeight="600">{graph.label}</text>
        </g>
      )
    }
    const countWord = ['', '', 'два', 'три', 'четыре'][figure.graphs.length] ?? String(figure.graphs.length)
    return (
      <svg viewBox={`0 0 ${width} ${panelHeight}`} style={{ maxWidth: width }} className={svgClass} role="img"
        aria-label={`${countWord} графика функций с номерами от 1 до ${figure.graphs.length}.`}>
        {figure.graphs.map(panel)}
      </svg>
    )
  }

  if (figure.kind === 'venn') {
    const [a, overlap, b, other] = figure.values
    return (
      <svg viewBox="0 0 280 118" className={svgClass} role="img"
        aria-label={`Диаграмма событий. Только A: ${a}, оба события: ${overlap}, только B: ${b}, вне событий: ${other}.`}>
        <rect x="14" y="12" width="252" height="96" rx="8" fill="none" stroke="currentColor" opacity=".45" />
        <circle cx="112" cy="60" r="39" className="fill-accent/10 stroke-accent" />
        <circle cx="164" cy="60" r="39" className="fill-sky-400/10 stroke-sky-400" />
        <g textAnchor="middle" fill="currentColor" fontSize="14">
          <text x="84" y="43">A</text><text x="190" y="43">B</text>
          <text x="101" y="68">{a}</text><text x="138" y="68">{overlap}</text><text x="175" y="68">{b}</text>
          <text x="235" y="94">{other}</text>
        </g>
      </svg>
    )
  }

  const [a, notA, ab, aNotB, notAB, notANotB] = figure.values
  return (
    <svg viewBox="0 0 320 148" className={svgClass} role="img"
      aria-label={`Дерево вероятностей. A: ${a}, не A: ${notA}. После A: B с вероятностью ${ab}, не B с вероятностью ${aNotB}. После не A: B с вероятностью ${notAB}, не B с вероятностью ${notANotB}.`}>
      <path d="M20 74 L120 38 M20 74 L120 110 M151 38 L265 20 M151 38 L265 56 M151 110 L265 92 M151 110 L265 128"
        fill="none" className="stroke-muted" />
      <circle cx="20" cy="74" r="3" className="fill-accent" />
      <g fill="currentColor" fontSize="13">
        <text x="126" y="42">A</text><text x="124" y="114">¬A</text>
        <text x="275" y="24">B</text><text x="275" y="60">¬B</text>
        <text x="275" y="96">B</text><text x="275" y="132">¬B</text>
      </g>
      <g textAnchor="middle" fontSize="12" className="fill-accent">
        <text x="68" y="47">{a}</text><text x="68" y="109">{notA}</text>
        <text x="206" y="20">{ab}</text><text x="206" y="62">{aNotB}</text>
        <text x="206" y="92">{notAB}</text><text x="206" y="134">{notANotB}</text>
      </g>
    </svg>
  )
}
