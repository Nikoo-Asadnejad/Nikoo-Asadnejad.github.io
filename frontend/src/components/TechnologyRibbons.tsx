import type { IconType } from "react-icons";
import {
  SiDotnet,
  SiDocker,
  SiElasticsearch,
  SiGit,
  SiGo,
  SiJavascript,
  SiKubernetes,
  SiLangchain,
  SiLanggraph,
  SiLinux,
  SiMongodb,
  SiPython,
  SiRabbitmq,
  SiRedis,
} from "react-icons/si";
import { VscCode, VscDatabase } from "react-icons/vsc";
import { technologyHighlights } from "@/content/portfolio";
import { ScrollReveal } from "@/components/ScrollReveal";
import styles from "./TechnologyRibbons.module.css";

type TechnologyIcon = (typeof technologyHighlights)[number]["icon"];

const icons: Record<TechnologyIcon, { Logo: IconType; color: string }> = {
  csharp: { Logo: VscCode, color: "#c89bff" },
  dotnet: { Logo: SiDotnet, color: "#c28bff" },
  sqlserver: { Logo: VscDatabase, color: "#72c9ff" },
  entityframework: { Logo: VscDatabase, color: "#aaafff" },
  rabbitmq: { Logo: SiRabbitmq, color: "#ffab72" },
  redis: { Logo: SiRedis, color: "#ff8ba6" },
  mongodb: { Logo: SiMongodb, color: "#66e7a5" },
  elasticsearch: { Logo: SiElasticsearch, color: "#67daca" },
  docker: { Logo: SiDocker, color: "#69c8ff" },
  kubernetes: { Logo: SiKubernetes, color: "#8aa8ff" },
  python: { Logo: SiPython, color: "#ffe38e" },
  go: { Logo: SiGo, color: "#60dbf4" },
  git: { Logo: SiGit, color: "#ffa18c" },
  javascript: { Logo: SiJavascript, color: "#ffe481" },
  linux: { Logo: SiLinux, color: "#f6d893" },
  langchain: { Logo: SiLangchain, color: "#84ecd3" },
  langgraph: { Logo: SiLanggraph, color: "#9ce5d2" },
};

export function TechnologyRibbons() {
  const laneCount = 3;
  const itemsPerLane = Math.ceil(technologyHighlights.length / laneCount);
  const lanes = Array.from({ length: laneCount }, (_, index) =>
    technologyHighlights.slice(index * itemsPerLane, (index + 1) * itemsPerLane),
  );

  return (
    <div className={styles.lanes}>
      {lanes.map((lane, index) => (
        <ScrollReveal className={styles.lane} effect="rise" delay={index * 100} key={index}>
          <div className={styles.track}>
            {[0, 1].map((copyIndex) => (
              <ul
                className={styles.set}
                aria-hidden={copyIndex === 1 ? true : undefined}
                role="list"
                key={copyIndex}
              >
                {lane.map(({ name, icon }) => {
                  const { Logo, color } = icons[icon];
                  return (
                    <li className={styles.item} key={name}>
                      <Logo aria-hidden="true" color={color} />
                      <span>{name}</span>
                    </li>
                  );
                })}
              </ul>
            ))}
          </div>
        </ScrollReveal>
      ))}
    </div>
  );
}
