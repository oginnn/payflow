"use client";

import { useEffect, useState, useCallback } from "react";
import { useRouter } from "next/navigation";
import {
  authApi,
  walletApi,
  getToken,
  removeToken,
  type User,
  type Wallet,
  type Transaction,
} from "@/lib/api";

function formatCurrency(amount: number) {
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(amount);
}

function formatDate(dateStr: string) {
  return new Intl.DateTimeFormat("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(dateStr));
}

export default function DashboardPage() {
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [wallet, setWallet] = useState<Wallet | null>(null);
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [loading, setLoading] = useState(true);

  // Pagination & Filter
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [hasNext, setHasNext] = useState(false);
  const [hasPrev, setHasPrev] = useState(false);
  const [filterType, setFilterType] = useState<"" | "TOPUP" | "TRANSFER">("");

  // Form states
  const [topUpAmount, setTopUpAmount] = useState("");
  const [transferToUserId, setTransferToUserId] = useState("");
  const [transferAmount, setTransferAmount] = useState("");
  const [actionLoading, setActionLoading] = useState(false);
  const [message, setMessage] = useState<{ type: "success" | "error"; text: string } | null>(null);

  const loadTransactions = useCallback(async (targetPage: number, targetType: string) => {
    const res = await walletApi.getTransactions({
      page: targetPage,
      limit: 5,
      type: targetType || undefined,
    });
    setTransactions(res.transactions);
    setPage(res.page);
    setTotalPages(Math.max(1, res.total_pages));
    setHasNext(res.has_next);
    setHasPrev(res.has_prev);
  }, []);

  const loadDashboard = useCallback(async () => {
    try {
      const [meRes, walletRes] = await Promise.all([
        authApi.me(),
        walletApi.getWallet(),
      ]);
      setUser(meRes.user);
      setWallet(walletRes.wallet);
      await loadTransactions(1, filterType);
    } catch {
      removeToken();
      router.push("/login");
    } finally {
      setLoading(false);
    }
  }, [router, filterType, loadTransactions]);

  useEffect(() => {
    if (!getToken()) {
      router.push("/login");
      return;
    }
    loadDashboard();
  }, [router, loadDashboard]);

  const handleLogout = () => {
    removeToken();
    router.push("/login");
  };

  const handleTopUp = async (e: React.FormEvent) => {
    e.preventDefault();
    setMessage(null);
    const amount = Number(topUpAmount);
    if (!amount || amount <= 0) return;

    setActionLoading(true);
    try {
      await walletApi.topUp(amount);
      setTopUpAmount("");
      setMessage({ type: "success", text: `Top-up of ${formatCurrency(amount)} successful!` });
      const walletRes = await walletApi.getWallet();
      setWallet(walletRes.wallet);
      await loadTransactions(1, filterType);
    } catch (err) {
      setMessage({
        type: "error",
        text: err instanceof Error ? err.message : "Top-up failed",
      });
    } finally {
      setActionLoading(false);
    }
  };

  const handleTransfer = async (e: React.FormEvent) => {
    e.preventDefault();
    setMessage(null);
    const toUserId = Number(transferToUserId);
    const amount = Number(transferAmount);
    if (!toUserId || !amount || amount <= 0) return;

    setActionLoading(true);
    try {
      await walletApi.transfer(toUserId, amount);
      setTransferToUserId("");
      setTransferAmount("");
      setMessage({
        type: "success",
        text: `Transferred ${formatCurrency(amount)} to User #${toUserId}!`,
      });
      const walletRes = await walletApi.getWallet();
      setWallet(walletRes.wallet);
      await loadTransactions(1, filterType);
    } catch (err) {
      setMessage({
        type: "error",
        text: err instanceof Error ? err.message : "Transfer failed",
      });
    } finally {
      setActionLoading(false);
    }
  };

  const handleFilterChange = async (type: "" | "TOPUP" | "TRANSFER") => {
    setFilterType(type);
    await loadTransactions(1, type);
  };

  if (loading) {
    return (
      <main className="min-h-screen flex items-center justify-center bg-slate-50">
        <p className="text-slate-500 text-sm">Loading wallet...</p>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-slate-50 text-slate-900">
      {/* Top Navbar */}
      <header className="bg-white border-b border-slate-200">
        <div className="max-w-5xl mx-auto px-4 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-xl font-bold text-slate-900">PayFlow</h1>
            <p className="text-xs text-slate-500">Digital Wallet Dashboard</p>
          </div>
          <div className="flex items-center gap-4">
            <div className="text-right">
              <p className="text-sm font-medium">{user?.name}</p>
              <p className="text-xs text-slate-500">User ID: #{user?.id}</p>
            </div>
            <button
              onClick={handleLogout}
              className="px-3.5 py-1.5 text-sm rounded-lg border border-slate-300 hover:bg-slate-100 transition cursor-pointer"
            >
              Logout
            </button>
          </div>
        </div>
      </header>

      <div className="max-w-5xl mx-auto px-4 py-8 space-y-6">
        {/* Alert Banner */}
        {message && (
          <div
            className={`p-3.5 rounded-xl border text-sm ${
              message.type === "success"
                ? "bg-emerald-50 border-emerald-200 text-emerald-700"
                : "bg-red-50 border-red-200 text-red-700"
            }`}
          >
            {message.text}
          </div>
        )}

        {/* Balance Card */}
        <section className="bg-blue-600 text-white rounded-2xl p-6 shadow-sm">
          <p className="text-sm text-blue-100">Available Balance</p>
          <p className="text-3xl font-bold mt-1">
            {formatCurrency(wallet?.balance ?? 0)}
          </p>
          <p className="text-xs text-blue-100 mt-3">
            Wallet ID: #{wallet?.id} &bull; Owner: {user?.email}
          </p>
        </section>

        {/* Actions Grid */}
        <section className="grid grid-cols-1 md:grid-cols-2 gap-6">
          {/* Top-Up Form */}
          <div className="bg-white rounded-2xl border border-slate-200 p-6 shadow-sm">
            <h2 className="text-base font-semibold">Top-Up Balance</h2>
            <p className="text-xs text-slate-500 mt-0.5">Add funds to your wallet instantly</p>
            <form onSubmit={handleTopUp} className="mt-4 space-y-3">
              <input
                type="number"
                min={1}
                required
                value={topUpAmount}
                onChange={(e) => setTopUpAmount(e.target.value)}
                placeholder="Amount (e.g. 50000)"
                className="w-full px-3.5 py-2 rounded-lg border border-slate-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
              <button
                type="submit"
                disabled={actionLoading}
                className="w-full py-2.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white text-sm font-medium transition cursor-pointer"
              >
                {actionLoading ? "Processing..." : "Top Up"}
              </button>
            </form>
          </div>

          {/* Transfer Form */}
          <div className="bg-white rounded-2xl border border-slate-200 p-6 shadow-sm">
            <h2 className="text-base font-semibold">Transfer Funds</h2>
            <p className="text-xs text-slate-500 mt-0.5">Send money to another PayFlow user ID</p>
            <form onSubmit={handleTransfer} className="mt-4 space-y-3">
              <div className="grid grid-cols-2 gap-3">
                <input
                  type="number"
                  min={1}
                  required
                  value={transferToUserId}
                  onChange={(e) => setTransferToUserId(e.target.value)}
                  placeholder="Recipient User ID"
                  className="w-full px-3.5 py-2 rounded-lg border border-slate-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
                <input
                  type="number"
                  min={1}
                  required
                  value={transferAmount}
                  onChange={(e) => setTransferAmount(e.target.value)}
                  placeholder="Amount"
                  className="w-full px-3.5 py-2 rounded-lg border border-slate-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
              <button
                type="submit"
                disabled={actionLoading}
                className="w-full py-2.5 rounded-lg bg-blue-600 hover:bg-blue-700 disabled:opacity-50 text-white text-sm font-medium transition cursor-pointer"
              >
                {actionLoading ? "Processing..." : "Send Transfer"}
              </button>
            </form>
          </div>
        </section>

        {/* Transaction History */}
        <section className="bg-white rounded-2xl border border-slate-200 p-6 shadow-sm">
          <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-4">
            <div>
              <h2 className="text-base font-semibold">Transaction History</h2>
              <p className="text-xs text-slate-500">Latest top-ups and transfers</p>
            </div>
            <div className="flex items-center gap-2">
              {(["", "TOPUP", "TRANSFER"] as const).map((type) => (
                <button
                  key={type || "ALL"}
                  onClick={() => handleFilterChange(type)}
                  className={`px-3 py-1.5 rounded-lg text-xs font-medium border transition cursor-pointer ${
                    filterType === type
                      ? "bg-slate-900 text-white border-slate-900"
                      : "bg-white text-slate-600 border-slate-300 hover:bg-slate-50"
                  }`}
                >
                  {type === "" ? "All" : type}
                </button>
              ))}
            </div>
          </div>

          <div className="overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead className="text-xs text-slate-500 uppercase border-b border-slate-200">
                <tr>
                  <th className="py-3 pr-4">Date</th>
                  <th className="py-3 pr-4">Type</th>
                  <th className="py-3 pr-4">From</th>
                  <th className="py-3 pr-4">To</th>
                  <th className="py-3 text-right">Amount</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {transactions.length === 0 ? (
                  <tr>
                    <td colSpan={5} className="py-6 text-center text-slate-400">
                      No transactions found.
                    </td>
                  </tr>
                ) : (
                  transactions.map((tx) => {
                    const isIncoming = tx.type === "TOPUP" || tx.to_user_id === user?.id;
                    return (
                      <tr key={tx.id}>
                        <td className="py-3 pr-4 text-slate-500 whitespace-nowrap">
                          {formatDate(tx.created_at)}
                        </td>
                        <td className="py-3 pr-4">
                          <span
                            className={`inline-block px-2 py-0.5 rounded-full text-xs font-medium ${
                              tx.type === "TOPUP"
                                ? "bg-emerald-50 text-emerald-700"
                                : "bg-blue-50 text-blue-700"
                            }`}
                          >
                            {tx.type}
                          </span>
                        </td>
                        <td className="py-3 pr-4 text-slate-600">
                          {tx.from_user_id ? `User #${tx.from_user_id}` : "-"}
                        </td>
                        <td className="py-3 pr-4 text-slate-600">User #{tx.to_user_id}</td>
                        <td
                          className={`py-3 text-right font-semibold whitespace-nowrap ${
                            isIncoming ? "text-emerald-600" : "text-red-600"
                          }`}
                        >
                          {isIncoming ? "+" : "-"}
                          {formatCurrency(tx.amount)}
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          <div className="flex items-center justify-between mt-4 pt-4 border-t border-slate-100 text-xs text-slate-500">
            <span>
              Page {page} of {totalPages}
            </span>
            <div className="flex gap-2">
              <button
                disabled={!hasPrev}
                onClick={() => loadTransactions(page - 1, filterType)}
                className="px-3 py-1.5 rounded-lg border border-slate-300 disabled:opacity-40 hover:bg-slate-50 cursor-pointer"
              >
                Previous
              </button>
              <button
                disabled={!hasNext}
                onClick={() => loadTransactions(page + 1, filterType)}
                className="px-3 py-1.5 rounded-lg border border-slate-300 disabled:opacity-40 hover:bg-slate-50 cursor-pointer"
              >
                Next
              </button>
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}