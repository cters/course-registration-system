export function Timetable() {
  return (
    <table>
      <thead>
        <tr>
          <th>Tiết</th>
          {[
            "Monday",
            "Tuesday",
            "Wednesday",
            "Thursday",
            "Friday",
            "Saturday",
            "Sunday",
          ].map((item) => (
            <th>{item}</th>
          ))}
        </tr>
      </thead>

      <tbody>
        {[1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15].map((period) => (
          <tr key={period}>
            <td>{period}</td>
            {Array.from({ length: 7 }).map((_, dayIndex) => (
              <td key={dayIndex}></td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
