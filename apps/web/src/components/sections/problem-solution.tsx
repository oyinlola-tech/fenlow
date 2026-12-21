"use client";

import { useState } from "react";
import { PROBLEM, SOLUTION } from "../../content/sections";
import { ProblemDiagram } from "./problem-diagram";
import { SolutionDiagram } from "./solution-diagram";

export function ProblemSolution() {
  const [view, setView] = useState<"problem" | "solution">("problem");
  const isSolution = view === "solution";

  return (
    <section id="how-it-works" className="problem" data-view={view}>
      <div className="problem-inner">
        <div
          role="group"
          aria-label="Switch between the problem and the solution"
          className="toggle"
        >
          <span className="toggle-thumb" aria-hidden="true" />
          <button type="button" aria-pressed={!isSolution} onClick={() => setView("problem")}>
            Problem
          </button>
          <button type="button" aria-pressed={isSolution} onClick={() => setView("solution")}>
            Solution
          </button>
        </div>
        <div className="problem-stack">
          <div className="problem-layer" aria-hidden={isSolution} data-active={!isSolution}>
            <header className="problem-header">
              <h2 className="text-h2">{PROBLEM.title}</h2>
              <p className="text-body text-secondary">{PROBLEM.body}</p>
            </header>
            <ProblemDiagram />
          </div>
          <div
            className="problem-layer is-overlay"
            aria-hidden={!isSolution}
            data-active={isSolution}
          >
            <header className="problem-header">
              <h2 className="text-h2">{SOLUTION.title}</h2>
              <p className="text-body text-secondary">{SOLUTION.body}</p>
            </header>
            <SolutionDiagram />
          </div>
        </div>
      </div>
    </section>
  );
}
