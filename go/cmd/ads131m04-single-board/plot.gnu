# plot.gnu
# Display the sampled data with Gnuplot by running with the command:
# $ gnuplot -persist < plot.gnu
set datafile separator ','
set xlabel 'sample number'
set ylabel 'ADC count'
plot 'node.csv' using 1 with lines, 'node.csv' using 2 with lines
