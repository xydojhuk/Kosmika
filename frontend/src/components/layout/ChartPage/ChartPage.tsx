import { HoraryChart } from '../../../features/horary-chart';
import type { ChartData } from '../../../types/chart';
import './ChartPage.css';

export default function ChartPage({ data }: { data: ChartData }) {
  return (
    <div className="page">
      <div className="page__inner">
        <div className="chart-card">
          <div className="chart-stage">
            <HoraryChart data={data} />
          </div>
        </div>
      </div>
    </div>
  );
}
